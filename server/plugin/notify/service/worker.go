package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	notifyConfig "github.com/kumo-group/koauth/plugin/notify/config"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/notify/service/channel"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

var deliveryWorkerOnce sync.Once

const deliverySweepInterval = 30 * time.Second
const maxDeliveryWorkerSlots = notifyConfig.MaxWorkerConcurrency

// StartDeliveryWorker 启动外发投递 Worker。租约模型沿用 report 已验证的实现：
// 清扫（独立 goroutine）+ 抢占领取 → 执行 → 收尾。
func StartDeliveryWorker(ctx context.Context) {
	deliveryWorkerOnce.Do(func() {
		startDeliverySweeper(ctx)
		for index := 0; index < maxDeliveryWorkerSlots; index++ {
			workerID := fmt.Sprintf("notify:%s:%d", uuid.NewString(), index)
			go deliveryWorkerLoop(ctx, workerID, index)
		}
		wakeDeliveryWorkers(RuntimeConfig().WorkerConcurrency)
		logger.Bg().Mod("notify").Info(fmt.Sprintf(
			"通知投递 Worker 已启动，槽位 %d，生效并发 %d",
			maxDeliveryWorkerSlots,
			RuntimeConfig().WorkerConcurrency,
		))
	})
}

func startDeliverySweeper(ctx context.Context) {
	go func() {
		// 启动时先扫一次，让进程重启后卡在 running 的投递立刻回到队列
		sweepExpiredDeliveries(ctx)
		ticker := time.NewTicker(deliverySweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sweepExpiredDeliveries(ctx)
				wakeDeliveryWorkers(RuntimeConfig().WorkerConcurrency)
			}
		}
	}()
}

// sweepExpiredDeliveries 回收租约过期的投递：还有重试余额的打回队列，
// 重试次数耗尽的判死。
func sweepExpiredDeliveries(ctx context.Context) {
	runtime := RuntimeConfig()
	if global.KMA_DB == nil || !runtime.DeliveryWorkerEnabled {
		return
	}
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))

	requeued := db.Model(new(model.Delivery)).
		Where("status = ? AND lease_until < ? AND attempt < ?", model.DeliveryRunning, now, runtime.MaxAttempts).
		Updates(map[string]any{"status": model.DeliveryQueued, "lease_owner": "", "lease_until": nil, "next_retry_at": now})
	if requeued.Error != nil {
		logger.WithCtx(ctx).Mod("notify").Err(requeued.Error).Error("回收超时通知投递失败")
	} else if requeued.RowsAffected > 0 {
		wakeDeliveryWorkers(int(requeued.RowsAffected))
	}
	if err := db.Model(new(model.Delivery)).
		Where("status = ? AND lease_until < ? AND attempt >= ?", model.DeliveryRunning, now, runtime.MaxAttempts).
		Updates(map[string]any{"status": model.DeliveryFailed, "lease_owner": "", "lease_until": nil, "error": "投递 Worker 多次中断"}).Error; err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("判定失联通知投递失败")
	}
	if err := db.Model(new(model.Delivery)).
		Where("status = ? AND attempt >= ? AND recalled_at IS NULL", model.DeliveryQueued, runtime.MaxAttempts).
		Updates(map[string]any{
			"status": model.DeliveryFailed, "lease_owner": "", "lease_until": nil,
			"next_retry_at": nil, "error": "投递已达到最大尝试次数",
		}).Error; err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("判定耗尽通知投递失败")
	}
}

func deliveryWorkerLoop(ctx context.Context, workerID string, workerIndex int) {
	runNotifyDeliveryWorkerLoop(ctx, deliveryWorkerWake[workerIndex], notifyWorkerFallbackInterval, func() {
		claimed, err := pollDeliveryWorkerOnce(ctx, workerID, workerIndex)
		if err != nil {
			logger.WithCtx(ctx).Mod("notify").Err(err).Error("领取通知投递任务失败")
		}
		if claimed {
			wakeDeliveryWorkers(1)
		}
	})
}

func pollDeliveryWorker(ctx context.Context, workerID string, workerIndex int) error {
	_, err := pollDeliveryWorkerOnce(ctx, workerID, workerIndex)
	return err
}

func pollDeliveryWorkerOnce(ctx context.Context, workerID string, workerIndex int) (bool, error) {
	runtime := RuntimeConfig()
	if global.KMA_DB == nil || !runtime.DeliveryWorkerEnabled || workerIndex >= runtime.WorkerConcurrency {
		return false, nil
	}
	entry, claimed, err := claimDelivery(ctx, workerID)
	if err != nil || !claimed {
		return false, err
	}
	executeDelivery(ctx, entry)
	return true, nil
}

func claimDelivery(ctx context.Context, workerID string) (model.Delivery, bool, error) {
	systemCtx := datascope.WithSystem(ctx)
	runtime := RuntimeConfig()
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(systemCtx)

	// 找候选：站内信在发送时已同步推送过，不进入外发队列
	candidateQuery := func() *gorm.DB {
		return db.Model(new(model.Delivery)).
			Where("status = ? AND channel <> ?", model.DeliveryQueued, model.ChannelInApp).
			Where("attempt < ?", runtime.MaxAttempts).
			Where("next_retry_at IS NULL OR next_retry_at <= ?", now).
			Where("recalled_at IS NULL")
	}
	var ready int64
	if err := candidateQuery().Count(&ready).Error; err != nil {
		return model.Delivery{}, false, err
	}
	if ready == 0 {
		return model.Delivery{}, false, nil
	}

	var candidate model.Delivery
	result := candidateQuery().Order("id ASC").Limit(1).Find(&candidate)
	if result.Error != nil {
		return model.Delivery{}, false, result.Error
	}
	if result.RowsAffected == 0 {
		return model.Delivery{}, false, nil
	}

	leaseUntil := now.Add(time.Duration(runtime.LeaseSeconds) * time.Second)
	result = db.Model(new(model.Delivery)).
		Where("id = ? AND status = ?", candidate.ID, model.DeliveryQueued).
		Updates(map[string]any{
			"status":      model.DeliveryRunning,
			"attempt":     gorm.Expr("attempt + 1"),
			"lease_owner": workerID,
			"lease_until": leaseUntil,
		})
	if result.Error != nil {
		return model.Delivery{}, false, result.Error
	}
	if result.RowsAffected != 1 {
		return model.Delivery{}, false, nil
	}
	if err := db.First(&candidate, candidate.ID).Error; err != nil {
		return model.Delivery{}, false, err
	}
	return candidate, true, nil
}

func executeDelivery(ctx context.Context, entry model.Delivery) {
	systemCtx := datascope.WithSystem(ctx)
	db := global.KMA_DB.WithContext(systemCtx)

	var message model.Message
	if err := db.First(&message, entry.MessageID).Error; err != nil {
		finishDelivery(ctx, entry, errors.New("消息不存在"), false)
		return
	}
	if message.RecalledAt != nil {
		markDeliverySuppressed(ctx, entry, "消息已撤回")
		return
	}
	tpl, err := loadTemplateByCode(systemCtx, message.TemplateCode)
	if err != nil {
		finishDelivery(ctx, entry, err, false)
		return
	}
	content, err := renderTemplate(tpl, entry.Channel, varsFromJSON(message.Payload))
	if err != nil {
		finishDelivery(ctx, entry, err, false)
		return
	}

	settings, err := resolveChannelSettings(systemCtx, entry)
	if err != nil {
		finishDelivery(ctx, entry, err, false)
		return
	}
	sender, err := channel.Get(entry.Channel)
	if err != nil {
		finishDelivery(ctx, entry, err, false)
		return
	}
	target := channel.Target{Type: entry.ReceiverType, UserID: entry.ReceiverID, Addr: entry.ReceiverAddr}
	if err = sender.Validate(target, settings); err != nil {
		finishDelivery(ctx, entry, err, false)
		return
	}

	sendErr := sender.Send(systemCtx, target, settings, channel.Content{
		MessageID:  message.ID,
		DeliveryID: entry.ID,
		Category:   message.Category,
		Title:      content.Title,
		Body:       content.Body,
		Link:       message.Link,
		Payload:    varsFromJSON(message.Payload),
	})
	finishDelivery(ctx, entry, sendErr, retryable(sendErr))
}

// retryable 判断失败是否值得重试。配置错误、参数非法、被策略拦截都不该重试，
// 否则只会把同一个错误重复 5 遍。
func retryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, channel.ErrOutboundBlocked) {
		return false
	}
	message := err.Error()
	for _, keyword := range []string{"非法", "为空", "不支持", "缺少", "未配置", "解析失败"} {
		if strings.Contains(message, keyword) {
			return false
		}
	}
	return true
}

func finishDelivery(ctx context.Context, entry model.Delivery, deliveryErr error, canRetry bool) {
	systemCtx := datascope.WithSystem(ctx)
	db := global.KMA_DB.WithContext(systemCtx)
	now := time.Now().UTC()

	if deliveryErr == nil {
		if err := db.Model(new(model.Delivery)).Where("id = ?", entry.ID).Updates(map[string]any{
			"status": model.DeliverySuccess, "sent_at": now, "error": "",
			"lease_owner": "", "lease_until": nil, "next_retry_at": nil,
		}).Error; err != nil {
			logger.WithCtx(ctx).Mod("notify").Err(err).Error("更新通知投递结果失败")
		}
		return
	}

	runtime := RuntimeConfig()
	updates := map[string]any{
		"error":       truncateError(deliveryErr.Error()),
		"lease_owner": "",
		"lease_until": nil,
	}
	if canRetry && entry.Attempt < runtime.MaxAttempts {
		retryAt := now.Add(retryDelay(entry.Attempt))
		updates["status"] = model.DeliveryQueued
		updates["next_retry_at"] = retryAt
	} else {
		updates["status"] = model.DeliveryFailed
		updates["next_retry_at"] = nil
	}
	if err := db.Model(new(model.Delivery)).Where("id = ?", entry.ID).Updates(updates).Error; err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("更新通知投递结果失败")
	}
}

func markDeliverySuppressed(ctx context.Context, entry model.Delivery, reason string) {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	if err := db.Model(new(model.Delivery)).Where("id = ?", entry.ID).Updates(map[string]any{
		"status": model.DeliverySuppressed, "error": reason,
		"lease_owner": "", "lease_until": nil, "next_retry_at": nil,
	}).Error; err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("标记通知投递抑制失败")
	}
}

// retryDelay 指数退避，封顶 30 分钟
func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	delay := time.Duration(1<<uint(attempt-1)) * time.Minute
	if delay > 30*time.Minute {
		delay = 30 * time.Minute
	}
	return delay
}

func truncateError(message string) string {
	runes := []rune(message)
	if len(runes) <= 1000 {
		return message
	}
	return string(runes[:1000])
}

func loadTemplateByCode(ctx context.Context, code string) (model.Template, error) {
	var tpl model.Template
	err := global.KMA_DB.WithContext(ctx).Where("code = ?", code).First(&tpl).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tpl, fmt.Errorf("%w: %s", ErrTemplateNotFound, code)
	}
	return tpl, err
}

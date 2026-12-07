package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/notify/service/channel"
	"gorm.io/gorm"
)

// Message 业务方发送消息的入参。这是 notify 对外最重要的接口，
// 调用方不需要关心走什么通道、如何重试、是否重复。
type Message struct {
	BizKey       string         // 业务幂等键，必填，例如 flow:task:12345:assign
	TemplateCode string         // 模板编码，必填
	Receivers    []ReceiverSpec // 接收人声明
	Vars         map[string]any // 模板变量
	Link         string         // 前端跳转地址
	BizType      string         // 业务对象类型
	BizID        string         // 业务对象ID
	SenderID     uint           // 发送者，0 表示系统
	Priority     string         // normal / high，high 穿透免打扰
	Channels     []string       // 可选，限定本次投递通道；为空时用模板声明的通道
	channelCodes map[string]string
	skipSuppress bool // 模板测试等内部场景跳过抑制窗口
}

// Send 发送一条消息。同步部分只做落库，外发一律交给 Worker 异步执行，
// 因此可以安全地在业务事务里调用，不会因为 SMTP 慢而拖长业务事务。
func Send(ctx context.Context, message Message) (model.SendResult, error) {
	return sendWithTemplateLoader(ctx, message, func(ctx context.Context) (model.Template, error) {
		return loadEnabledTemplate(ctx, message.TemplateCode)
	})
}

func sendWithTemplateLoader(
	ctx context.Context,
	message Message,
	loadTemplate func(context.Context) (model.Template, error),
) (model.SendResult, error) {
	result := model.SendResult{}
	bizKey := strings.TrimSpace(message.BizKey)
	if bizKey == "" {
		return result, errors.New("bizKey 不能为空")
	}

	// 幂等：同一业务键重复调用直接返回既有消息，不产生第二次投递
	var existing model.Message
	existingQuery := global.KMA_DB.WithContext(ctx).Model(new(model.Message)).Where("biz_key = ?", bizKey)
	var existingCount int64
	if err := existingQuery.Count(&existingCount).Error; err != nil {
		return result, err
	}
	if existingCount > 0 {
		if err := existingQuery.Limit(1).Find(&existing).Error; err != nil {
			return result, err
		}
		result.MessageID = existing.ID
		result.Duplicated = true
		return result, nil
	}

	tpl, err := loadTemplate(ctx)
	if err != nil {
		return result, err
	}
	vars := message.Vars
	if vars == nil {
		vars = map[string]any{}
	}
	if err = validateVars(tpl, vars); err != nil {
		return result, err
	}

	targetChannels := intersectChannels(templateChannels(tpl), message.Channels)
	if len(targetChannels) == 0 {
		return result, errors.New("模板没有可用的投递通道")
	}

	receivers, err := resolveReceivers(ctx, message.Receivers)
	if err != nil {
		return result, err
	}
	if receivers.empty() {
		return result, ErrNoReceiver
	}
	runtime := RuntimeConfig()
	if receivers.count() > runtime.MaxReceiversPerMessage {
		return result, fmt.Errorf("%w: %d > %d", ErrTooManyReceivers, receivers.count(), runtime.MaxReceiversPerMessage)
	}

	titleRender, err := renderTemplate(tpl, model.ChannelInApp, vars)
	if err != nil {
		return result, err
	}
	priority := message.Priority
	if priority != model.PriorityHigh {
		priority = model.PriorityNormal
	}

	record := model.Message{
		BizKey:       bizKey,
		TemplateCode: tpl.Code,
		Category:     tpl.Category,
		Title:        titleRender.Title,
		Payload:      varsToJSON(vars),
		SenderID:     message.SenderID,
		BizType:      strings.TrimSpace(message.BizType),
		BizID:        strings.TrimSpace(message.BizID),
		Link:         strings.TrimSpace(message.Link),
		Priority:     priority,
	}

	preferences, err := loadPreferences(ctx, receivers.userIDs, tpl.Category)
	if err != nil {
		return result, err
	}
	contacts, err := userContacts(ctx, receivers.userIDs)
	if err != nil {
		return result, err
	}

	now := time.Now().UTC()
	deliveries, suppressed := buildDeliveries(buildDeliveryInput{
		channels:     targetChannels,
		channelCodes: message.channelCodes,
		receivers:    receivers,
		contacts:     contacts,
		preferences:  preferences,
		priority:     priority,
		now:          now,
	})
	if len(deliveries) == 0 {
		return result, ErrNoReceiver
	}

	suppressedByWindow := 0
	if !message.skipSuppress {
		suppressedByWindow, err = applySuppressWindow(ctx, tpl.Code, deliveries, runtime.SuppressWindowMinutes, now)
		if err != nil {
			return result, err
		}
	}

	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if createErr := tx.Create(&record).Error; createErr != nil {
			return createErr
		}
		for index := range deliveries {
			deliveries[index].MessageID = record.ID
		}
		return tx.Create(&deliveries).Error
	})
	if err != nil {
		return result, err
	}

	result.MessageID = record.ID
	result.Deliveries = len(deliveries)
	result.Suppressed = suppressed + suppressedByWindow

	wakeDeliveryWorkers(readyExternalDeliveryCount(deliveries, now))
	pushInAppImmediately(ctx, record, tpl, vars, deliveries)
	return result, nil
}

func readyExternalDeliveryCount(deliveries []model.Delivery, now time.Time) int {
	count := 0
	for _, item := range deliveries {
		if item.Channel == model.ChannelInApp || item.Status != model.DeliveryQueued {
			continue
		}
		if item.NextRetryAt == nil || !item.NextRetryAt.After(now) {
			count++
		}
	}
	return count
}

type buildDeliveryInput struct {
	channels     []string
	channelCodes map[string]string
	receivers    resolvedReceivers
	contacts     map[uint]userContact
	preferences  preferenceMatrix
	priority     string
	now          time.Time
}

// buildDeliveries 把「通道 × 接收人」展开为投递记录，并在此处应用偏好与免打扰。
func buildDeliveries(input buildDeliveryInput) ([]model.Delivery, int) {
	deliveries := make([]model.Delivery, 0, len(input.channels)*input.receivers.count())
	seen := map[string]struct{}{}
	suppressed := 0

	appendDelivery := func(item model.Delivery) {
		item.ChannelCode = input.channelCodes[item.Channel]
		key := item.Channel + "|" + item.ReceiverKey
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		deliveries = append(deliveries, item)
	}

	for _, channelCode := range input.channels {
		for _, userID := range input.receivers.userIDs {
			if !input.preferences.channelEnabled(userID, channelCode) {
				suppressed++
				continue
			}
			item := model.Delivery{
				Channel:      channelCode,
				ReceiverType: model.ReceiverUser,
				ReceiverID:   userID,
				ReceiverKey:  receiverKeyOf(model.ReceiverUser, userID, ""),
				Status:       model.DeliveryQueued,
			}
			switch channelCode {
			case model.ChannelInApp:
				// 站内信不受免打扰影响：用户自己进系统时看得到
			case model.ChannelEmail:
				contact := input.contacts[userID]
				if strings.TrimSpace(contact.Email) == "" {
					suppressed++
					continue
				}
				item.ReceiverAddr = contact.Email
				applyQuiet(&item, input, userID)
			case model.ChannelSMS:
				contact := input.contacts[userID]
				if strings.TrimSpace(contact.Phone) == "" {
					suppressed++
					continue
				}
				item.ReceiverAddr = contact.Phone
				applyQuiet(&item, input, userID)
			default:
				// webhook 类通道不按用户寻址，跳过用户接收人
				continue
			}
			appendDelivery(item)
		}

		switch channelCode {
		case model.ChannelEmail:
			for _, addr := range input.receivers.emails {
				appendDelivery(model.Delivery{
					Channel: channelCode, ReceiverType: model.ReceiverEmail, ReceiverAddr: addr,
					ReceiverKey: receiverKeyOf(model.ReceiverEmail, 0, addr), Status: model.DeliveryQueued,
				})
			}
		case model.ChannelSMS:
			for _, addr := range input.receivers.phones {
				appendDelivery(model.Delivery{
					Channel: channelCode, ReceiverType: model.ReceiverPhone, ReceiverAddr: addr,
					ReceiverKey: receiverKeyOf(model.ReceiverPhone, 0, addr), Status: model.DeliveryQueued,
				})
			}
		case model.ChannelWebhook:
			for _, addr := range input.receivers.webhooks {
				appendDelivery(model.Delivery{
					Channel: channelCode, ReceiverType: model.ReceiverWebhook, ReceiverAddr: addr,
					ReceiverKey: receiverKeyOf(model.ReceiverWebhook, 0, addr), Status: model.DeliveryQueued,
				})
			}
		}
	}
	return deliveries, suppressed
}

// applyQuiet 免打扰时段内推迟外发，而不是丢弃
func applyQuiet(item *model.Delivery, input buildDeliveryInput, userID uint) {
	if input.priority == model.PriorityHigh {
		return
	}
	if until := input.preferences.quietUntil(userID, input.now); until != nil {
		item.NextRetryAt = until
	}
}

// applySuppressWindow 抑制窗口：同一模板对同一接收人在窗口内已经发过就不再重复打扰。
// 命中的投递直接落成 suppressed 状态，保留记录便于审计，而不是悄悄丢掉。
func applySuppressWindow(ctx context.Context, templateCode string, deliveries []model.Delivery, windowMinutes int, now time.Time) (int, error) {
	if windowMinutes <= 0 || len(deliveries) == 0 {
		return 0, nil
	}
	since := now.Add(-time.Duration(windowMinutes) * time.Minute)
	keys := make([]string, 0, len(deliveries))
	for _, item := range deliveries {
		if item.Channel == model.ChannelInApp {
			continue // 站内信不做抑制，否则用户会漏看
		}
		keys = append(keys, item.ReceiverKey)
	}
	if len(keys) == 0 {
		return 0, nil
	}

	type recentRow struct {
		Channel     string
		ReceiverKey string
	}
	var rows []recentRow
	err := global.KMA_DB.WithContext(ctx).
		Model(new(model.Delivery)).
		Select("kma_notify_deliveries.channel", "kma_notify_deliveries.receiver_key").
		Joins("JOIN kma_notify_messages ON kma_notify_messages.id = kma_notify_deliveries.message_id").
		Where("kma_notify_messages.template_code = ?", templateCode).
		Where("kma_notify_deliveries.receiver_key IN ?", keys).
		Where("kma_notify_deliveries.created_at >= ?", since).
		Where("kma_notify_deliveries.status IN ?", []string{model.DeliveryQueued, model.DeliveryRunning, model.DeliverySuccess}).
		Find(&rows).Error
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	recent := map[string]struct{}{}
	for _, row := range rows {
		recent[row.Channel+"|"+row.ReceiverKey] = struct{}{}
	}

	count := 0
	for index := range deliveries {
		if deliveries[index].Channel == model.ChannelInApp {
			continue
		}
		if _, hit := recent[deliveries[index].Channel+"|"+deliveries[index].ReceiverKey]; hit {
			deliveries[index].Status = model.DeliverySuppressed
			deliveries[index].Error = fmt.Sprintf("%d 分钟内已发送过同模板消息，已抑制", windowMinutes)
			count++
		}
	}
	return count, nil
}

// pushInAppImmediately 站内信在线加速推送。失败只记日志：消息已落库，
// 用户上线后靠收件箱接口补齐，不能因为推送失败让整个发送失败。
func pushInAppImmediately(ctx context.Context, record model.Message, tpl model.Template, vars map[string]any, deliveries []model.Delivery) {
	content, err := renderTemplate(tpl, model.ChannelInApp, vars)
	if err != nil {
		logger.WithCtx(ctx).Mod("notify").Err(err).Error("站内信渲染失败")
		return
	}
	sender, err := channel.Get(model.ChannelInApp)
	if err != nil {
		return
	}
	for _, item := range deliveries {
		if item.Channel != model.ChannelInApp || item.Status != model.DeliveryQueued {
			continue
		}
		_ = sender.Send(ctx, channel.Target{Type: item.ReceiverType, UserID: item.ReceiverID}, channel.Settings{}, channel.Content{
			MessageID:  record.ID,
			DeliveryID: item.ID,
			Category:   record.Category,
			Title:      content.Title,
			Body:       content.Body,
			Link:       record.Link,
		})
	}
}

func intersectChannels(allowed, requested []string) []string {
	if len(requested) == 0 {
		return allowed
	}
	allowSet := map[string]struct{}{}
	for _, item := range allowed {
		allowSet[item] = struct{}{}
	}
	result := make([]string, 0, len(requested))
	for _, item := range requested {
		item = strings.TrimSpace(item)
		if _, ok := allowSet[item]; ok {
			result = append(result, item)
		}
	}
	return result
}

func loadEnabledTemplate(ctx context.Context, code string) (model.Template, error) {
	var tpl model.Template
	code = strings.TrimSpace(code)
	if code == "" {
		return tpl, ErrTemplateNotFound
	}
	err := global.KMA_DB.WithContext(ctx).Where("code = ?", code).First(&tpl).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tpl, fmt.Errorf("%w: %s", ErrTemplateNotFound, code)
	}
	if err != nil {
		return tpl, err
	}
	if !tpl.Enabled {
		return tpl, fmt.Errorf("%w: %s", ErrTemplateDisabled, code)
	}
	return tpl, nil
}

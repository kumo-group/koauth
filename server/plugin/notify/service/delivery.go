package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/notify/model"
)

type deliveryService struct{}

// List 投递审计，联表带出消息标题便于定位
func (s *deliveryService) List(ctx context.Context, search model.DeliverySearch) ([]model.DeliveryItem, int64, error) {
	limit, offset := search.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).
		Model(new(model.Delivery)).
		Joins("JOIN kma_notify_messages ON kma_notify_messages.id = kma_notify_deliveries.message_id AND kma_notify_messages.deleted_at IS NULL").
		Joins("LEFT JOIN sys_users AS receiver_user ON kma_notify_deliveries.channel = ? AND receiver_user.id = kma_notify_deliveries.receiver_id AND receiver_user.deleted_at IS NULL", model.ChannelInApp)

	if search.MessageID != 0 {
		db = db.Where("kma_notify_deliveries.message_id = ?", search.MessageID)
	}
	if search.Channel != "" {
		db = db.Where("kma_notify_deliveries.channel = ?", search.Channel)
	}
	if search.Status != "" {
		db = db.Where("kma_notify_deliveries.status = ?", search.Status)
	}
	if receiver := strings.TrimSpace(search.Receiver); receiver != "" {
		like := "%" + receiver + "%"
		db = db.Where("kma_notify_deliveries.receiver_addr LIKE ? OR kma_notify_deliveries.receiver_key LIKE ?", like, like)
	}
	if search.StartAt != nil {
		db = db.Where("kma_notify_deliveries.created_at >= ?", search.StartAt)
	}
	if search.EndAt != nil {
		db = db.Where("kma_notify_deliveries.created_at <= ?", search.EndAt)
	}
	if keyword := strings.TrimSpace(search.Keyword); keyword != "" {
		db = db.Where("kma_notify_messages.title LIKE ?", "%"+keyword+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}

	var items []model.DeliveryItem
	err := db.Select(
		"kma_notify_deliveries.*",
		"kma_notify_messages.title AS title",
		"kma_notify_messages.category AS category",
		"kma_notify_messages.template_code AS template_code",
		"COALESCE(NULLIF(receiver_user.nick_name, ''), receiver_user.username, '') AS receiver_name",
	).Order("kma_notify_deliveries.id DESC").Find(&items).Error
	return items, total, err
}

// Resend 手工重发。只有失败或被抑制的记录可以重发，成功的不再重复打扰用户；
// 重置 attempt 让它重新获得完整的重试预算。
func (s *deliveryService) Resend(ctx context.Context, ids []uint) (int64, error) {
	if len(ids) == 0 {
		return 0, errors.New("请选择要重发的投递记录")
	}
	now := time.Now().UTC()
	result := global.KMA_DB.WithContext(ctx).Model(new(model.Delivery)).
		Where("id IN ?", ids).
		Where("status IN ?", []string{model.DeliveryFailed, model.DeliverySuppressed}).
		Where("channel <> ?", model.ChannelInApp).
		Where("recalled_at IS NULL").
		Updates(map[string]any{
			"status": model.DeliveryQueued, "attempt": 0, "error": "",
			"next_retry_at": now, "lease_owner": "", "lease_until": nil,
		})
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, errors.New("没有可重发的记录：只有失败或被抑制且未撤回的外发投递可以重发")
	}
	wakeDeliveryWorkers(int(result.RowsAffected))
	return result.RowsAffected, nil
}

// PurgeExpiredInbox 清理过期站内信，由插件启动时的后台任务周期调用
func PurgeExpiredInbox(ctx context.Context) (int64, error) {
	days := RuntimeConfig().InboxRetentionDays
	if days <= 0 {
		return 0, nil
	}
	deadline := time.Now().UTC().AddDate(0, 0, -days)
	result := global.KMA_DB.WithContext(ctx).
		Where("channel = ? AND created_at < ?", model.ChannelInApp, deadline).
		Delete(new(model.Delivery))
	return result.RowsAffected, result.Error
}

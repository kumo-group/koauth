package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/pkg/sse"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/gorm"
)

// Recall 撤回一条消息。语义是「让未读的人看不到，已读的人留痕」，不是物理删除。
//
//   - 未读站内信：标记撤回，收件箱不再返回，未读数立即减少
//   - 已读站内信：保留并标记，前端展示为"该消息已被撤回"
//   - 仍在队列中的外发投递：置为 suppressed，不再发出
//   - 已送达的外发投递：无法收回，只记录撤回时间并在返回值中如实告知
func Recall(ctx context.Context, messageID uint, operatorID uint, isAdmin bool, reason string) (model.RecallResult, error) {
	result := model.RecallResult{MessageID: messageID}
	if messageID == 0 {
		return result, ErrMessageNotFound
	}

	var message model.Message
	err := global.KMA_DB.WithContext(ctx).First(&message, messageID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return result, ErrMessageNotFound
	}
	if err != nil {
		return result, err
	}
	if message.RecalledAt != nil {
		return result, ErrAlreadyRecalled
	}
	// 系统消息只有管理员能撤回，其余消息发送者本人或管理员可撤回
	if !isAdmin && (message.SenderID == 0 || message.SenderID != operatorID) {
		return result, ErrRecallForbidden
	}

	now := time.Now().UTC()
	var recalledUserIDs []uint

	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(new(model.Message)).Where("id = ?", messageID).Updates(map[string]any{
			"recalled_at":   now,
			"recall_reason": strings.TrimSpace(reason),
		}).Error; err != nil {
			return err
		}

		// 未读站内信：撤回并收集接收人，稍后推送撤回事件
		if err := tx.Model(new(model.Delivery)).
			Where("message_id = ? AND channel = ? AND read_at IS NULL", messageID, model.ChannelInApp).
			Pluck("receiver_id", &recalledUserIDs).Error; err != nil {
			return err
		}
		unread := tx.Model(new(model.Delivery)).
			Where("message_id = ? AND channel = ? AND read_at IS NULL AND recalled_at IS NULL", messageID, model.ChannelInApp).
			Update("recalled_at", now)
		if unread.Error != nil {
			return unread.Error
		}
		result.InAppRecalled = unread.RowsAffected

		// 已读站内信：保留但打上撤回标记
		read := tx.Model(new(model.Delivery)).
			Where("message_id = ? AND channel = ? AND read_at IS NOT NULL AND recalled_at IS NULL", messageID, model.ChannelInApp).
			Update("recalled_at", now)
		if read.Error != nil {
			return read.Error
		}
		result.InAppAlreadyRead = read.RowsAffected

		// 仍在队列中的外发投递：直接停发
		stopped := tx.Model(new(model.Delivery)).
			Where("message_id = ? AND channel <> ? AND status IN ?", messageID, model.ChannelInApp,
				[]string{model.DeliveryQueued, model.DeliveryRunning}).
			Updates(map[string]any{
				"status": model.DeliverySuppressed, "recalled_at": now,
				"error": "消息已撤回", "lease_owner": "", "lease_until": nil, "next_retry_at": nil,
			})
		if stopped.Error != nil {
			return stopped.Error
		}
		result.OutboundStopped = stopped.RowsAffected

		// 已经送达的外发投递：收不回来了，只留痕
		sent := tx.Model(new(model.Delivery)).
			Where("message_id = ? AND channel <> ? AND status = ?", messageID, model.ChannelInApp, model.DeliverySuccess).
			Update("recalled_at", now)
		if sent.Error != nil {
			return sent.Error
		}
		result.OutboundSent = sent.RowsAffected
		return nil
	})
	if err != nil {
		return result, err
	}

	pushRecallEvent(messageID, recalledUserIDs)
	return result, nil
}

// pushRecallEvent 通知在线用户从列表移除该消息并刷新未读数
func pushRecallEvent(messageID uint, userIDs []uint) {
	if len(userIDs) == 0 {
		return
	}
	payload, err := json.Marshal(map[string]any{"messageID": messageID})
	if err != nil {
		return
	}
	sse.Default().PublishToUsers(userIDs, sse.Event{Name: model.EventRecall, Data: string(payload)})
}

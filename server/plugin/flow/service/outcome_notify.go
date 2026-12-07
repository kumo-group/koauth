package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	notifyService "github.com/kumo-group/koauth/plugin/notify/service"
	"gorm.io/gorm"
)

func (s *NotificationService) processOutcomeBatch(
	ctx context.Context,
	db *gorm.DB,
	workerID string,
	now time.Time,
	workUUID *uuid.UUID,
	config model.FlowConfig,
	limit int,
) (int, error) {
	if limit <= 0 {
		return 0, nil
	}
	if err := failExhaustedOutcomeNotifications(db, now, config.NotifyMaxAttempts, workUUID); err != nil {
		return 0, err
	}
	query := outcomeNotificationCandidateQuery(db, now, config.NotifyMaxAttempts, workUUID)
	var count int64
	if err := query.Count(&count).Error; err != nil || count == 0 {
		return 0, err
	}
	var works []model.TransitionExample
	if err := query.Order("outcome_notify_next_retry_at ASC, id ASC").Limit(limit).Find(&works).Error; err != nil {
		return 0, err
	}
	processed := 0
	for index := range works {
		claimed, err := claimOutcomeNotification(
			db, &works[index], workerID, now, config.NotifyLeaseSeconds, config.NotifyMaxAttempts,
		)
		if err != nil {
			return processed, err
		}
		if !claimed {
			continue
		}
		processed++
		s.processClaimedOutcome(ctx, works[index], config, now)
	}
	return processed, nil
}

func failExhaustedOutcomeNotifications(db *gorm.DB, now time.Time, maxAttempts int, workUUID *uuid.UUID) error {
	query := db.Model(new(model.TransitionExample)).Where(
		`((outcome_notify_state = ? AND outcome_notify_attempt >= ?) OR
		(outcome_notify_state = ? AND outcome_notify_attempt > ? AND
		(outcome_notify_lease_until IS NULL OR outcome_notify_lease_until < ?)))`,
		model.NotifyStatePending, maxAttempts,
		model.NotifyStateSending, maxAttempts, now,
	)
	if workUUID != nil && *workUUID != uuid.Nil {
		query = query.Where("work_uuid = ?", *workUUID)
	}
	return query.Updates(map[string]any{
		"outcome_notify_state":         model.NotifyStateFailed,
		"outcome_notify_next_retry_at": nil,
		"outcome_notify_lease_owner":   "",
		"outcome_notify_lease_until":   nil,
		"outcome_notify_last_error": gorm.Expr(
			"CASE WHEN outcome_notify_last_error = '' THEN ? ELSE outcome_notify_last_error END",
			"流程结果通知补偿已达到最大尝试次数",
		),
	}).Error
}

func outcomeNotificationCandidateQuery(
	db *gorm.DB,
	now time.Time,
	maxAttempts int,
	workUUID *uuid.UUID,
) *gorm.DB {
	query := db.Model(new(model.TransitionExample)).Where(
		`(outcome_notify_state = ? AND outcome_notify_attempt < ? AND
		(outcome_notify_next_retry_at IS NULL OR outcome_notify_next_retry_at <= ?) AND
		(outcome_notify_lease_until IS NULL OR outcome_notify_lease_until < ?)) OR
		(outcome_notify_state = ? AND outcome_notify_attempt <= ? AND
		(outcome_notify_lease_until IS NULL OR outcome_notify_lease_until < ?))`,
		model.NotifyStatePending, maxAttempts, now, now,
		model.NotifyStateSending, maxAttempts, now,
	)
	if workUUID != nil && *workUUID != uuid.Nil {
		query = query.Where("work_uuid = ?", *workUUID)
	}
	return query
}

func claimOutcomeNotification(
	db *gorm.DB,
	work *model.TransitionExample,
	workerID string,
	now time.Time,
	leaseSeconds int,
	maxAttempts int,
) (bool, error) {
	if workerID == "" {
		workerID = "flow-notify"
	}
	if work.OutcomeNotifyState != model.NotifyStatePending && work.OutcomeNotifyState != model.NotifyStateSending {
		return false, nil
	}
	if leaseSeconds <= 0 {
		leaseSeconds = 60
	}
	leaseUntil := now.Add(time.Duration(leaseSeconds) * time.Second)
	query := db.Model(new(model.TransitionExample)).
		Where("id = ? AND outcome_notify_state = ?", work.ID, work.OutcomeNotifyState).
		Where("outcome_notify_lease_until IS NULL OR outcome_notify_lease_until < ?", now)
	updates := map[string]any{
		"outcome_notify_state":       model.NotifyStateSending,
		"outcome_notify_lease_owner": workerID,
		"outcome_notify_lease_until": &leaseUntil,
	}
	if work.OutcomeNotifyState == model.NotifyStatePending {
		query = query.
			Where("outcome_notify_attempt < ?", maxAttempts).
			Where("outcome_notify_next_retry_at IS NULL OR outcome_notify_next_retry_at <= ?", now)
		updates["outcome_notify_attempt"] = gorm.Expr("outcome_notify_attempt + 1")
	}
	result := query.Updates(updates)
	if result.Error != nil || result.RowsAffected != 1 {
		return false, result.Error
	}
	if work.OutcomeNotifyState == model.NotifyStatePending {
		work.OutcomeNotifyAttempt++
	}
	work.OutcomeNotifyState = model.NotifyStateSending
	work.OutcomeNotifyLeaseOwner = workerID
	work.OutcomeNotifyLeaseUntil = &leaseUntil
	return true, nil
}

func (s *NotificationService) processClaimedOutcome(
	ctx context.Context,
	work model.TransitionExample,
	config model.FlowConfig,
	now time.Time,
) {
	message, err := buildWorkOutcomeNotification(ctx, work)
	if err != nil {
		s.finishOutcomeNotification(ctx, work, model.NotifyStatePending, 0, err, config, now)
		return
	}
	result, err := sendNotifyMessage(ctx, message)
	if err != nil {
		s.finishOutcomeNotification(ctx, work, model.NotifyStatePending, 0, err, config, now)
		return
	}
	s.finishOutcomeNotification(ctx, work, model.NotifyStateSent, result.MessageID, nil, config, now)
}

func buildWorkOutcomeNotification(ctx context.Context, work model.TransitionExample) (notifyService.Message, error) {
	var templateCode, action string
	switch work.Status {
	case model.WorkStatusCompleted:
		templateCode, action = flowWorkFinishedTemplate, "finished"
	case model.WorkStatusRejected:
		templateCode, action = flowWorkRejectedTemplate, "rejected"
	default:
		return notifyService.Message{}, errors.New("流程结果通知状态无效")
	}
	flow, exists, err := findFlowByUUID(global.KMA_DB.WithContext(ctx), work.FlowUUID)
	if err != nil {
		return notifyService.Message{}, err
	}
	if !exists {
		return notifyService.Message{}, errors.New("结果通知所属流程定义不存在")
	}
	return notifyService.Message{
		BizKey:       fmt.Sprintf("flow:work:%s:%s", work.WorkUUID, action),
		TemplateCode: templateCode,
		Receivers:    []notifyService.ReceiverSpec{notifyService.Users(work.Starter)},
		Vars: map[string]any{
			"flowName":  flow.Name,
			"workTitle": work.Title,
			"serialNo":  work.SerialNo,
		},
		Link:     flowWorkDetailLink(work.WorkUUID),
		BizType:  "flow_work",
		BizID:    work.WorkUUID.String(),
		SenderID: work.Operator,
		Priority: flowNotifyPriority(work.Urgency),
	}, nil
}

func (s *NotificationService) finishOutcomeNotification(
	ctx context.Context,
	work model.TransitionExample,
	targetState string,
	messageID uint,
	notifyErr error,
	config model.FlowConfig,
	now time.Time,
) {
	updates := map[string]any{
		"outcome_notify_state":         targetState,
		"outcome_notify_message_id":    messageID,
		"outcome_notify_lease_owner":   "",
		"outcome_notify_lease_until":   nil,
		"outcome_notify_last_error":    "",
		"outcome_notify_next_retry_at": nil,
	}
	if notifyErr != nil {
		updates["outcome_notify_last_error"] = truncateFlowNotifyError(notifyErr.Error())
		if work.OutcomeNotifyAttempt >= config.NotifyMaxAttempts {
			updates["outcome_notify_state"] = model.NotifyStateFailed
		} else {
			updates["outcome_notify_next_retry_at"] = now.Add(flowNotifyRetryDelay(work.OutcomeNotifyAttempt))
		}
	}
	global.KMA_DB.WithContext(ctx).Model(new(model.TransitionExample)).
		Where(
			"id = ? AND outcome_notify_state = ? AND outcome_notify_lease_owner = ?",
			work.ID, model.NotifyStateSending, strings.TrimSpace(work.OutcomeNotifyLeaseOwner),
		).
		Updates(updates)
}

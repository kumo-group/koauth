package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/flow/model"
	notifyService "github.com/kumo-group/koauth/plugin/notify/service"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const (
	flowTaskAssignedTemplate = "flow_task_assigned"
	flowTaskUrgedTemplate    = "flow_task_urged"
	flowCCReceivedTemplate   = "flow_cc_received"
	flowWorkFinishedTemplate = "flow_work_finished"
	flowWorkRejectedTemplate = "flow_work_rejected"
	flowWorkDetailPathPrefix = "/layout/flowCenter/work/"
)

func flowWorkDetailLink(workUUID uuid.UUID) string {
	return flowWorkDetailPathPrefix + workUUID.String()
}

var (
	sendNotifyMessage   = notifyService.Send
	recallNotifyMessage = notifyService.Recall
)

type NotificationService struct{}

var flowNotificationWorkerOnce sync.Once

// ProcessBatch claims and processes one bounded notification compensation batch.
// workUUID limits immediate post-commit processing; nil is the periodic global scan.
func (s *NotificationService) ProcessBatch(
	ctx context.Context,
	workerID string,
	now time.Time,
	workUUID *uuid.UUID,
) (int, error) {
	if global.KMA_DB == nil {
		return 0, nil
	}
	config := RuntimeFlowConfig()
	if config.NotifyBatchSize <= 0 || config.NotifyMaxAttempts <= 0 {
		return 0, nil
	}
	systemCtx := datascope.WithSystem(ctx)
	db := global.KMA_DB.WithContext(systemCtx)
	if err := failExhaustedNotificationTasks(db, now, config.NotifyMaxAttempts, workUUID); err != nil {
		return 0, err
	}
	candidates := notificationCandidateQuery(db, now, config.NotifyMaxAttempts, workUUID)
	var count int64
	if err := candidates.Count(&count).Error; err != nil {
		return 0, err
	}

	processed := 0
	if count > 0 {
		var rows []model.FlowTask
		if err := candidates.Order("notify_next_retry_at ASC, id ASC").Limit(config.NotifyBatchSize).Find(&rows).Error; err != nil {
			return 0, err
		}
		for index := range rows {
			claimed, err := claimNotificationTask(
				db,
				&rows[index],
				strings.TrimSpace(workerID),
				now,
				config.NotifyLeaseSeconds,
				config.NotifyMaxAttempts,
			)
			if err != nil {
				return processed, err
			}
			if !claimed {
				continue
			}
			processed++
			s.processClaimedTask(systemCtx, rows[index], config, now)
		}
	}
	remaining := config.NotifyBatchSize - processed
	if remaining <= 0 {
		return processed, nil
	}
	outcomeProcessed, err := s.processOutcomeBatch(
		systemCtx, db, strings.TrimSpace(workerID), now, workUUID, config, remaining,
	)
	return processed + outcomeProcessed, err
}

func failExhaustedNotificationTasks(db *gorm.DB, now time.Time, maxAttempts int, workUUID *uuid.UUID) error {
	query := db.Model(new(model.FlowTask)).Where(
		`((
			notify_state IN ? AND notify_attempt >= ?
		) OR (
			notify_state IN ? AND notify_attempt > ?
			AND (notify_lease_until IS NULL OR notify_lease_until < ?)
		))`,
		[]string{model.NotifyStatePending, model.NotifyStateRecallPending}, maxAttempts,
		[]string{model.NotifyStateSending, model.NotifyStateRecalling}, maxAttempts, now,
	)
	if workUUID != nil && *workUUID != uuid.Nil {
		query = query.Where("work_uuid = ?", *workUUID)
	}
	return query.Updates(map[string]any{
		"notify_state":         model.NotifyStateFailed,
		"notify_next_retry_at": nil,
		"notify_lease_owner":   "",
		"notify_lease_until":   nil,
		"notify_last_error": gorm.Expr(
			"CASE WHEN notify_last_error = '' THEN ? ELSE notify_last_error END",
			"通知补偿已达到最大尝试次数",
		),
	}).Error
}

// ProcessWork drains immediately-due notification coordination for one work.
func (s *NotificationService) ProcessWork(ctx context.Context, workUUID uuid.UUID) error {
	if workUUID == uuid.Nil {
		return nil
	}
	workerID := "flow-immediate:" + uuid.NewString()
	for {
		processed, err := s.ProcessBatch(ctx, workerID, time.Now().UTC(), &workUUID)
		if err != nil {
			return err
		}
		if processed < RuntimeFlowConfig().NotifyBatchSize {
			return nil
		}
	}
}

// SendUrges emits a separate idempotent event for each pending reminded task.
func (s *NotificationService) SendUrges(ctx context.Context, workUUID uuid.UUID) error {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	query := db.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND task_type = ? AND status = ? AND remind_count > 0", workUUID, model.TaskTypeApprove, model.TaskStatusPending)
	var count int64
	if err := query.Count(&count).Error; err != nil || count == 0 {
		return err
	}
	var tasks []model.FlowTask
	if err := query.Order("id ASC").Find(&tasks).Error; err != nil {
		return err
	}
	for _, task := range tasks {
		if err := s.SendTaskUrge(ctx, task); err != nil {
			return err
		}
	}
	return nil
}

// SendTaskUrge registers one idempotent reminder event for a task.
func (s *NotificationService) SendTaskUrge(ctx context.Context, task model.FlowTask) error {
	if task.ID == 0 || task.Status != model.TaskStatusPending || task.RemindCount <= 0 {
		return errors.New("催办任务状态无效")
	}
	message, err := buildTaskNotification(datascope.WithSystem(ctx), task)
	if err != nil {
		return err
	}
	message.TemplateCode = flowTaskUrgedTemplate
	message.BizKey = fmt.Sprintf("flow:task:%d:urge:%d", task.ID, task.RemindCount)
	message.Vars["remindCount"] = task.RemindCount
	message.Priority = "high"
	_, err = sendNotifyMessage(datascope.WithSystem(ctx), message)
	return err
}

func triggerWorkNotifications(ctx context.Context, workUUID uuid.UUID) {
	if err := (&NotificationService{}).ProcessWork(ctx, workUUID); err != nil {
		logger.WithCtx(ctx).Mod("flow").Err(err).Error("触发流程任务通知失败")
	}
}

func triggerWorkOutcome(ctx context.Context, work model.TransitionExample) {
	if err := (&NotificationService{}).ProcessWork(ctx, work.WorkUUID); err != nil {
		logger.WithCtx(ctx).Mod("flow").Err(err).Error("触发流程结果通知失败")
	}
}

func triggerWorkUrges(ctx context.Context, workUUID uuid.UUID) {
	if err := (&NotificationService{}).SendUrges(ctx, workUUID); err != nil {
		logger.WithCtx(ctx).Mod("flow").Err(err).Error("触发流程催办通知失败")
	}
}

// StartNotificationWorker starts the periodic task notification compensation loop.
func StartNotificationWorker(ctx context.Context) {
	flowNotificationWorkerOnce.Do(func() {
		go func() {
			workerID := "flow-notify:" + uuid.NewString()
			for {
				config := RuntimeFlowConfig()
				timer := time.NewTimer(flowWorkerFallbackInterval(config))
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				config = RuntimeFlowConfig()
				if !config.NotifyCompensationEnabled || global.KMA_DB == nil {
					continue
				}
				if _, err := (&NotificationService{}).ProcessBatch(ctx, workerID, time.Now().UTC(), nil); err != nil {
					logger.WithCtx(ctx).Mod("flow").Err(err).Error("流程通知补偿失败")
				}
			}
		}()
	})
}

func notificationCandidateQuery(db *gorm.DB, now time.Time, maxAttempts int, workUUID *uuid.UUID) *gorm.DB {
	query := db.Model(new(model.FlowTask)).
		Where(
			`(
				notify_state IN ?
				AND notify_attempt < ?
				AND (notify_next_retry_at IS NULL OR notify_next_retry_at <= ?)
				AND (notify_lease_until IS NULL OR notify_lease_until < ?)
			) OR (
				notify_state IN ?
				AND notify_attempt <= ?
				AND (notify_lease_until IS NULL OR notify_lease_until < ?)
			)`,
			[]string{model.NotifyStatePending, model.NotifyStateRecallPending},
			maxAttempts,
			now,
			now,
			[]string{model.NotifyStateSending, model.NotifyStateRecalling},
			maxAttempts,
			now,
		)
	if workUUID != nil && *workUUID != uuid.Nil {
		query = query.Where("work_uuid = ?", *workUUID)
	}
	return query
}

func claimNotificationTask(
	db *gorm.DB,
	task *model.FlowTask,
	workerID string,
	now time.Time,
	leaseSeconds int,
	maxAttempts int,
) (bool, error) {
	if workerID == "" {
		workerID = "flow-notify"
	}
	targetState := task.NotifyState
	incrementAttempt := false
	switch task.NotifyState {
	case model.NotifyStatePending:
		targetState = model.NotifyStateSending
		incrementAttempt = true
	case model.NotifyStateRecallPending:
		targetState = model.NotifyStateRecalling
		incrementAttempt = true
	case model.NotifyStateSending, model.NotifyStateRecalling:
	default:
		return false, nil
	}
	if leaseSeconds <= 0 {
		leaseSeconds = 60
	}
	leaseUntil := now.Add(time.Duration(leaseSeconds) * time.Second)
	query := db.Model(new(model.FlowTask)).
		Where("id = ? AND notify_state = ?", task.ID, task.NotifyState).
		Where("notify_lease_until IS NULL OR notify_lease_until < ?", now)
	updates := map[string]any{
		"notify_state":       targetState,
		"notify_lease_owner": workerID,
		"notify_lease_until": &leaseUntil,
	}
	if incrementAttempt {
		query = query.
			Where("notify_attempt < ?", maxAttempts).
			Where("notify_next_retry_at IS NULL OR notify_next_retry_at <= ?", now)
		updates["notify_attempt"] = gorm.Expr("notify_attempt + 1")
	} else {
		query = query.Where("notify_attempt <= ?", maxAttempts)
	}
	result := query.Updates(updates)
	if result.Error != nil || result.RowsAffected != 1 {
		return false, result.Error
	}
	task.NotifyState = targetState
	if incrementAttempt {
		task.NotifyAttempt++
	}
	task.NotifyLeaseOwner = workerID
	task.NotifyLeaseUntil = &leaseUntil
	return true, nil
}

func (s *NotificationService) processClaimedTask(ctx context.Context, task model.FlowTask, config model.FlowConfig, now time.Time) {
	switch task.NotifyState {
	case model.NotifyStateSending:
		if task.Status != model.TaskStatusPending {
			s.finishNotification(ctx, task, model.NotifyStateSkipped, 0, nil, config, now)
			return
		}
		message, err := buildTaskNotification(ctx, task)
		if err != nil {
			s.finishNotification(ctx, task, model.NotifyStatePending, 0, err, config, now)
			return
		}
		result, err := sendNotifyMessage(ctx, message)
		if err != nil {
			s.finishNotification(ctx, task, model.NotifyStatePending, 0, err, config, now)
			return
		}
		s.finishNotification(ctx, task, model.NotifyStateSent, result.MessageID, nil, config, now)
	case model.NotifyStateRecalling:
		if task.NotifyMessageID == 0 {
			s.finishNotification(ctx, task, model.NotifyStateSkipped, 0, nil, config, now)
			return
		}
		_, err := recallNotifyMessage(ctx, task.NotifyMessageID, 0, true, "流程任务已失效")
		if errors.Is(err, notifyService.ErrAlreadyRecalled) {
			err = nil
		}
		if err != nil {
			s.finishNotification(ctx, task, model.NotifyStateRecallPending, task.NotifyMessageID, err, config, now)
			return
		}
		s.finishNotification(ctx, task, model.NotifyStateRecalled, task.NotifyMessageID, nil, config, now)
	}
}

func buildTaskNotification(ctx context.Context, task model.FlowTask) (notifyService.Message, error) {
	db := global.KMA_DB.WithContext(ctx)
	work, exists, err := findWorkForParticipant(db, task.WorkUUID)
	if err != nil {
		return notifyService.Message{}, err
	}
	if !exists {
		return notifyService.Message{}, errors.New("通知任务所属流程实例不存在")
	}
	flow, exists, err := findFlowByUUID(db, work.FlowUUID)
	if err != nil {
		return notifyService.Message{}, err
	}
	if !exists {
		return notifyService.Message{}, errors.New("通知任务所属流程定义不存在")
	}
	step, exists, err := findStepByID(db, task.StepID)
	if err != nil {
		return notifyService.Message{}, err
	}
	if !exists {
		return notifyService.Message{}, errors.New("通知任务所属步骤不存在")
	}

	templateCode := flowTaskAssignedTemplate
	bizAction := "assign"
	if task.TaskType == model.TaskTypeCC {
		templateCode = flowCCReceivedTemplate
		bizAction = "cc"
	}
	return notifyService.Message{
		BizKey:       fmt.Sprintf("flow:task:%d:%s", task.ID, bizAction),
		TemplateCode: templateCode,
		Receivers:    []notifyService.ReceiverSpec{notifyService.Users(task.AssigneeID)},
		Vars: map[string]any{
			"flowName":  flow.Name,
			"workTitle": work.Title,
			"serialNo":  work.SerialNo,
			"nodeTitle": step.NodeTitle,
		},
		Link:     flowWorkDetailLink(work.WorkUUID),
		BizType:  "flow_task",
		BizID:    formatUint(task.ID),
		SenderID: work.Starter,
		Priority: flowNotifyPriority(work.Urgency),
	}, nil
}

func (s *NotificationService) finishNotification(
	ctx context.Context,
	task model.FlowTask,
	targetState string,
	messageID uint,
	notifyErr error,
	config model.FlowConfig,
	now time.Time,
) {
	updates := map[string]any{
		"notify_state":         targetState,
		"notify_message_id":    messageID,
		"notify_lease_owner":   "",
		"notify_lease_until":   nil,
		"notify_last_error":    "",
		"notify_next_retry_at": nil,
	}
	if notifyErr != nil {
		updates["notify_last_error"] = truncateFlowNotifyError(notifyErr.Error())
		if task.NotifyAttempt >= config.NotifyMaxAttempts {
			updates["notify_state"] = model.NotifyStateFailed
		} else {
			updates["notify_next_retry_at"] = now.Add(flowNotifyRetryDelay(task.NotifyAttempt))
		}
	}
	global.KMA_DB.WithContext(ctx).Model(new(model.FlowTask)).
		Where("id = ? AND notify_state = ? AND notify_lease_owner = ?", task.ID, task.NotifyState, task.NotifyLeaseOwner).
		Updates(updates)
}

func flowNotifyRetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 10 {
		attempt = 10
	}
	delay := time.Duration(1<<uint(attempt-1)) * time.Minute
	if delay > 30*time.Minute {
		return 30 * time.Minute
	}
	return delay
}

func truncateFlowNotifyError(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) > 1000 {
		runes = runes[:1000]
	}
	return string(runes)
}

func flowNotifyPriority(urgency string) string {
	if urgency == "high" || urgency == "urgent" {
		return "high"
	}
	return "normal"
}

func formatUint(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}

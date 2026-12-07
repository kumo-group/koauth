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
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

var flowTimeoutWorkerOnce sync.Once

type TimeoutService struct{}

// ProcessBatch claims and handles one bounded batch of overdue approval tasks.
func (s *TimeoutService) ProcessBatch(ctx context.Context, workerID string, now time.Time) (int, error) {
	if global.KMA_DB == nil {
		return 0, nil
	}
	config := RuntimeFlowConfig()
	if config.NotifyBatchSize <= 0 || config.NotifyMaxAttempts <= 0 {
		return 0, nil
	}
	workerID = strings.TrimSpace(workerID)
	if workerID == "" {
		workerID = "flow-timeout:" + uuid.NewString()
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	candidates := timeoutCandidateQuery(db, now, config.NotifyMaxAttempts)
	var count int64
	if err := candidates.Count(&count).Error; err != nil || count == 0 {
		return 0, err
	}

	var tasks []model.FlowTask
	if err := candidates.Order("due_at ASC, id ASC").Limit(config.NotifyBatchSize).Find(&tasks).Error; err != nil {
		return 0, err
	}
	processed := 0
	var firstErr error
	for index := range tasks {
		claimed, err := claimTimeoutTask(
			db, &tasks[index], workerID, now, config.NotifyLeaseSeconds, config.NotifyMaxAttempts,
		)
		if err != nil {
			return processed, err
		}
		if !claimed {
			continue
		}
		processed++
		if err = s.processClaimedTask(ctx, tasks[index], config, now); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return processed, firstErr
}

func timeoutCandidateQuery(db *gorm.DB, now time.Time, maxAttempts int) *gorm.DB {
	return db.Model(new(model.FlowTask)).
		Where("task_type = ? AND status = ?", model.TaskTypeApprove, model.TaskStatusPending).
		Where("due_at IS NOT NULL AND due_at <= ?", now).
		Where("timeout_attempt < ?", maxAttempts).
		Where("timeout_lease_until IS NULL OR timeout_lease_until < ?", now)
}

func claimTimeoutTask(
	db *gorm.DB,
	task *model.FlowTask,
	workerID string,
	now time.Time,
	leaseSeconds int,
	maxAttempts int,
) (bool, error) {
	if task == nil || task.ID == 0 {
		return false, nil
	}
	if leaseSeconds <= 0 {
		leaseSeconds = 60
	}
	leaseUntil := now.Add(time.Duration(leaseSeconds) * time.Second)
	result := db.Model(new(model.FlowTask)).
		Where("id = ? AND task_type = ? AND status = ?", task.ID, model.TaskTypeApprove, model.TaskStatusPending).
		Where("due_at IS NOT NULL AND due_at <= ?", now).
		Where("timeout_attempt < ?", maxAttempts).
		Where("timeout_lease_until IS NULL OR timeout_lease_until < ?", now).
		Updates(map[string]any{
			"timeout_lease_owner": workerID,
			"timeout_lease_until": &leaseUntil,
		})
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected != 1 {
		return false, nil
	}
	task.TimeoutLeaseOwner = workerID
	task.TimeoutLeaseUntil = &leaseUntil
	return true, nil
}

func (s *TimeoutService) processClaimedTask(
	ctx context.Context,
	task model.FlowTask,
	config model.FlowConfig,
	now time.Time,
) error {
	var err error
	switch config.TaskExpireAction {
	case "remind":
		err = s.processReminder(ctx, &task, config, now)
	case "auto_approve":
		_, err = (&TaskService{}).completeSystem(ctx, model.CompleteTask{
			TaskID: task.ID, Action: model.StepActionApprove, Comment: "系统超时自动同意",
		})
	case "auto_reject":
		_, err = (&TaskService{}).completeSystem(ctx, model.CompleteTask{
			TaskID: task.ID, Action: model.StepActionReject, Comment: "系统超时自动驳回",
		})
	default:
		err = fmt.Errorf("未知的任务超时动作 %s", config.TaskExpireAction)
	}
	if err == nil {
		return nil
	}
	if recordErr := recordTimeoutFailure(
		global.KMA_DB.WithContext(datascope.WithSystem(ctx)), task, now, config.NotifyMaxAttempts, err,
	); recordErr != nil {
		return errors.Join(err, recordErr)
	}
	return err
}

func (s *TimeoutService) processReminder(
	ctx context.Context,
	task *model.FlowTask,
	config model.FlowConfig,
	now time.Time,
) error {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	if task.TimeoutLastError == "" {
		result := db.Model(new(model.FlowTask)).
			Where(
				"id = ? AND status = ? AND timeout_lease_owner = ?",
				task.ID, model.TaskStatusPending, task.TimeoutLeaseOwner,
			).
			UpdateColumn("remind_count", gorm.Expr("remind_count + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("超时任务已被并发更新")
		}
		task.RemindCount++
		if err := db.Model(new(model.TransitionExampleStep)).
			Where("id = ? AND status = ?", task.StepID, model.StepStatusActive).
			Updates(map[string]any{
				"remind_count":        gorm.Expr("remind_count + 1"),
				"last_remind_at":      &now,
				"last_remind_by":      0,
				"last_remind_comment": "系统超时催办",
			}).Error; err != nil {
			return err
		}
	}

	if err := (&NotificationService{}).SendTaskUrge(ctx, *task); err != nil {
		return err
	}
	interval := time.Duration(config.RemindIntervalMinutes) * time.Minute
	if interval <= 0 {
		interval = time.Hour
	}
	nextDue := now.Add(interval)
	result := db.Model(new(model.FlowTask)).
		Where(
			"id = ? AND status = ? AND timeout_lease_owner = ?",
			task.ID, model.TaskStatusPending, task.TimeoutLeaseOwner,
		).
		Updates(map[string]any{
			"due_at":              &nextDue,
			"timeout_attempt":     0,
			"timeout_lease_owner": "",
			"timeout_lease_until": nil,
			"timeout_last_error":  "",
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("超时催办结果已被并发更新")
	}
	return nil
}

func recordTimeoutFailure(
	db *gorm.DB,
	task model.FlowTask,
	now time.Time,
	maxAttempts int,
	cause error,
) error {
	attempt := task.TimeoutAttempt + 1
	if attempt > maxAttempts {
		attempt = maxAttempts
	}
	nextDue := now.Add(timeoutRetryDelay(attempt))
	message := cause.Error()
	if len(message) > 1000 {
		message = message[:1000]
	}
	result := db.Model(new(model.FlowTask)).
		Where(
			"id = ? AND status = ? AND timeout_lease_owner = ?",
			task.ID, model.TaskStatusPending, task.TimeoutLeaseOwner,
		).
		Updates(map[string]any{
			"due_at":              &nextDue,
			"timeout_attempt":     attempt,
			"timeout_last_error":  message,
			"timeout_lease_owner": "",
			"timeout_lease_until": nil,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("记录超时任务失败时任务已被并发更新")
	}
	return nil
}

func timeoutRetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 6 {
		attempt = 6
	}
	return time.Duration(1<<(attempt-1)) * time.Minute
}

// StartTimeoutWorker starts the periodic overdue-task compensation loop.
func StartTimeoutWorker(ctx context.Context) {
	flowTimeoutWorkerOnce.Do(func() {
		go func() {
			workerID := "flow-timeout:" + uuid.NewString()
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
				if err := pollTimeoutWorker(ctx, workerID, config); err != nil {
					logger.WithCtx(ctx).Mod("flow").Err(err).Error("流程任务超时补偿失败")
				}
			}
		}()
	})
}

func pollTimeoutWorker(ctx context.Context, workerID string, config model.FlowConfig) error {
	if global.KMA_DB == nil || !config.TimeoutWorkerEnabled {
		return nil
	}
	_, err := (&TimeoutService{}).ProcessBatch(ctx, workerID, time.Now().UTC())
	return err
}

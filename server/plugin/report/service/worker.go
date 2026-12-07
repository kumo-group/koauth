package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const exportLeaseDuration = 2 * time.Minute
const exportSweepInterval = 30 * time.Second
const maxExportAttempts = 3
const maxExportWorkerSlots = 64

var exportWorkerOnce sync.Once

func StartExportWorker(ctx context.Context) {
	exportWorkerOnce.Do(func() {
		host, _ := os.Hostname()
		workerGroup := host + ":" + uuid.NewString()
		for index := 0; index < maxExportWorkerSlots; index++ {
			go exportWorkerLoop(ctx, fmt.Sprintf("%s:%d", workerGroup, index), index)
		}
		startExportSweeper(ctx)
		wakeExportWorkers(plugin.GetConfig().MaxConcurrentExports)
		logger.Bg().Mod("report").Field("worker_slots", maxExportWorkerSlots).Field("active_limit", plugin.GetConfig().MaxConcurrentExports).Info("报表导出 Worker 已启动")
	})
}

func startExportSweeper(ctx context.Context) {
	go func() {
		// 启动时先扫一次，让进程重启后卡住的任务立刻回到队列，而不是等第一个 tick
		sweepExpiredExportRuns(ctx)
		ticker := time.NewTicker(exportSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if global.KMA_DB == nil {
					continue
				}
				sweepExpiredExportRuns(ctx)
				wakeExportWorkers(plugin.GetConfig().MaxConcurrentExports)
			}
		}
	}()
}

func sweepExpiredExportRuns(ctx context.Context) {
	if global.KMA_DB == nil || !plugin.GetConfig().ExportWorkerEnabled {
		return
	}
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	if err := db.Model(&model.Run{}).
		Where("status = ? AND lease_until < ? AND attempt < ?", model.RunStatusRunning, now, maxExportAttempts).
		Updates(map[string]any{"status": model.RunStatusQueued, "lease_owner": "", "lease_until": nil, "error_reason": "lease_expired"}).Error; err != nil {
		logger.Bg().Mod("report").Err(err).Error("回收超时导出任务失败")
	}
	if err := db.Model(&model.Run{}).
		Where("status = ? AND lease_until < ? AND attempt >= ?", model.RunStatusRunning, now, maxExportAttempts).
		Updates(map[string]any{"status": model.RunStatusFailed, "finished_at": now, "error_reason": "worker_lost", "error_message": "导出 Worker 多次中断"}).Error; err != nil {
		logger.Bg().Mod("report").Err(err).Error("判定失联导出任务失败")
	}
}

func exportWorkerLoop(ctx context.Context, workerID string, workerIndex int) {
	runReportWorkerLoop(ctx, exportWorkerWake[workerIndex], reportWorkerFallbackInterval, func() {
		claimed, err := pollExportWorkerOnce(ctx, workerID, workerIndex)
		if err != nil {
			logger.Bg().Mod("report").Err(err).Error("领取报表任务失败")
		}
		if claimed {
			wakeExportWorkers(1)
		}
	})
}

func pollExportWorker(ctx context.Context, workerID string, workerIndex int) error {
	_, err := pollExportWorkerOnce(ctx, workerID, workerIndex)
	return err
}

func pollExportWorkerOnce(ctx context.Context, workerID string, workerIndex int) (bool, error) {
	config := plugin.GetConfig()
	if global.KMA_DB == nil || !config.ExportWorkerEnabled || workerIndex >= config.MaxConcurrentExports {
		return false, nil
	}
	run, claimed, err := claimExportRun(ctx, workerID)
	if err != nil || !claimed {
		return false, err
	}
	started := time.Now()
	if err = executeClaimedRun(ctx, run); err != nil {
		finishExportRun(run, started, err)
	}
	return true, nil
}

func executeClaimedRun(parent context.Context, run model.Run) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		nextHeartbeat := time.Now().Add(30 * time.Second)
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				canceled, err := runCanceled(context.Background(), run.ID)
				if err != nil || canceled {
					cancel()
					return
				}
				if time.Now().Before(nextHeartbeat) {
					continue
				}
				lease := time.Now().UTC().Add(exportLeaseDuration)
				result := global.KMA_DB.WithContext(datascope.WithSystem(context.Background())).Model(&model.Run{}).
					Where("id = ? AND status = ? AND lease_owner = ?", run.ID, model.RunStatusRunning, run.LeaseOwner).
					Update("lease_until", lease)
				if result.Error != nil || result.RowsAffected != 1 {
					cancel()
					return
				}
				nextHeartbeat = time.Now().Add(30 * time.Second)
			}
		}
	}()
	err := processExportRun(ctx, run)
	close(done)
	return err
}

func claimExportRun(ctx context.Context, workerID string) (model.Run, bool, error) {
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	candidateQuery := func() *gorm.DB {
		return db.Model(new(model.Run)).Where("status = ? AND cancel_requested = ?", model.RunStatusQueued, false)
	}
	var ready int64
	if err := candidateQuery().Count(&ready).Error; err != nil {
		return model.Run{}, false, err
	}
	if ready == 0 {
		return model.Run{}, false, nil
	}

	var candidate model.Run
	result := candidateQuery().Order("id ASC").Limit(1).Find(&candidate)
	if result.Error != nil {
		return model.Run{}, false, result.Error
	}
	if result.RowsAffected == 0 {
		return model.Run{}, false, nil
	}
	leaseUntil := now.Add(exportLeaseDuration)
	result = db.Model(new(model.Run)).
		Where("id = ? AND status = ? AND cancel_requested = ?", candidate.ID, model.RunStatusQueued, false).
		Updates(map[string]any{"status": model.RunStatusRunning, "lease_owner": workerID, "lease_until": leaseUntil, "started_at": now, "attempt": gorm.Expr("attempt + 1")})
	if result.Error != nil {
		return model.Run{}, false, result.Error
	}
	if result.RowsAffected != 1 {
		return model.Run{}, false, nil
	}
	if err := db.First(&candidate, candidate.ID).Error; err != nil {
		return model.Run{}, false, err
	}
	return candidate, true, nil
}

func finishExportRun(run model.Run, started time.Time, runErr error) {
	now := time.Now().UTC()
	status, reason, message := model.RunStatusFailed, exportErrorReason(runErr), safeExportError(runErr)
	if errors.Is(runErr, context.Canceled) {
		status, reason, message = model.RunStatusCanceled, "canceled", "导出已取消"
	}
	if shouldRetryExport(run, runErr) {
		status = model.RunStatusQueued
		now = time.Time{}
	}
	updates := map[string]any{
		"status": status, "duration_ms": time.Since(started).Milliseconds(), "error_reason": reason,
		"error_message": message, "lease_owner": "", "lease_until": nil,
	}
	if !now.IsZero() {
		updates["finished_at"] = now
	}
	ctx := datascope.WithSystem(context.Background())
	if err := global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Where("id = ? AND status = ? AND lease_owner = ?", run.ID, model.RunStatusRunning, run.LeaseOwner).Updates(updates).Error; err != nil {
		logger.Bg().Mod("report").Err(err).Field("run_id", run.ID).Error("更新报表任务状态失败")
	}
	logger.Bg().Mod("report").Err(runErr).Field("run_id", run.ID).Field("status", status).Error("报表导出执行失败")
}

func shouldRetryExport(run model.Run, err error) bool {
	if run.Attempt >= maxExportAttempts || errors.Is(err, context.Canceled) || errors.Is(err, ErrReportForbidden) || errors.Is(err, ErrReportLimit) {
		return false
	}
	var validation *ValidationError
	return !errors.As(err, &validation)
}

func exportErrorReason(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, ErrReportForbidden):
		return "forbidden"
	case errors.Is(err, ErrReportLimit):
		return "limit"
	default:
		var validation *ValidationError
		if errors.As(err, &validation) {
			return "validation"
		}
		return "internal"
	}
}

func safeExportError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "报表导出超时"
	case errors.Is(err, ErrReportForbidden):
		return "报表或数据集权限不足"
	case errors.Is(err, ErrReportLimit):
		return err.Error()
	}
	var validation *ValidationError
	if errors.As(err, &validation) {
		return validation.Message
	}
	return "报表导出失败，请联系管理员"
}

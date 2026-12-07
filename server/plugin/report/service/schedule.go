package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/robfig/cron/v3"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var reportSchedulerOnce sync.Once

func (s ReportService) SaveSchedule(ctx context.Context, input model.SaveSchedule) (model.Schedule, error) {
	input.Name, input.Spec, input.Timezone, input.Format = strings.TrimSpace(input.Name), strings.TrimSpace(input.Spec), strings.TrimSpace(input.Timezone), strings.ToLower(strings.TrimSpace(input.Format))
	if input.ReportID == 0 || input.Name == "" || len([]rune(input.Name)) > 128 {
		return model.Schedule{}, validationError("调度报表和名称不合法")
	}
	permission, err := reportPermissionFor(ctx, global.KMA_DB, input.ReportID)
	if err != nil {
		return model.Schedule{}, err
	}
	if !permission.CanSchedule {
		return model.Schedule{}, ErrReportForbidden
	}
	var report model.Report
	if err = global.KMA_DB.WithContext(ctx).First(&report, input.ReportID).Error; err != nil {
		return model.Schedule{}, normalizeNotFound(err)
	}
	if input.Enabled && (report.Status != model.ReportStatusEnabled || report.PublishedRevisionID == nil) {
		return model.Schedule{}, validationError("启用调度前必须先发布并启用报表")
	}
	if report.PublishedRevisionID != nil {
		var revision model.Revision
		if err = global.KMA_DB.WithContext(ctx).First(&revision, *report.PublishedRevisionID).Error; err != nil {
			return model.Schedule{}, normalizeNotFound(err)
		}
		var definition model.Definition
		if err = json.Unmarshal(revision.DefinitionJSON, &definition); err != nil {
			return model.Schedule{}, validationError("报表发布版本已损坏")
		}
		if err = validateRuntimeParameters(definition, input.Parameters); err != nil {
			return model.Schedule{}, err
		}
	}
	if !isSupportedExportFormat(input.Format) {
		return model.Schedule{}, validationError("调度格式不受支持")
	}
	if input.Timezone == "" {
		input.Timezone = "Asia/Shanghai"
	}
	next, err := nextScheduleTime(input.Spec, input.Timezone, time.Now())
	if err != nil {
		return model.Schedule{}, validationError(err.Error())
	}
	if len(input.Recipients) > 50 {
		return model.Schedule{}, validationError("收件人最多 50 个")
	}
	recipients := make([]string, 0, len(input.Recipients))
	seen := make(map[string]struct{})
	for _, recipient := range input.Recipients {
		recipient = strings.TrimSpace(strings.ToLower(recipient))
		address, parseErr := mail.ParseAddress(recipient)
		if parseErr != nil || address.Address != recipient {
			return model.Schedule{}, validationError(fmt.Sprintf("邮箱 %s 不合法", recipient))
		}
		if _, exists := seen[recipient]; !exists {
			recipients = append(recipients, recipient)
			seen[recipient] = struct{}{}
		}
	}
	paramsJSON, err := json.Marshal(input.Parameters)
	if err != nil {
		return model.Schedule{}, validationError("调度参数无法序列化")
	}
	recipientsJSON, _ := json.Marshal(recipients)
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil || identity.UserID == 0 {
		return model.Schedule{}, ErrReportForbidden
	}
	schedule := model.Schedule{
		ReportID: input.ReportID, Name: input.Name, Spec: input.Spec, Timezone: input.Timezone,
		Format: input.Format, ParametersJSON: datatypes.JSON(paramsJSON), RecipientsJSON: datatypes.JSON(recipientsJSON),
		RunAsUserID: identity.UserID, RunAsAuthority: identity.AuthorityID, Enabled: input.Enabled,
	}
	if input.Enabled {
		schedule.NextRunAt = &next
	}
	if input.ID == 0 {
		var count int64
		if err := global.KMA_DB.WithContext(ctx).Model(&model.Schedule{}).Where("report_id = ?", input.ReportID).Count(&count).Error; err != nil {
			return schedule, err
		}
		limits := plugin.GetConfig()
		if count >= int64(limits.MaxSchedulesPerReport) {
			return schedule, fmt.Errorf("%w: 每个报表最多 %d 个调度", ErrReportLimit, limits.MaxSchedulesPerReport)
		}
		if err := global.KMA_DB.WithContext(ctx).Create(&schedule).Error; err != nil {
			return schedule, err
		}
		return schedule, nil
	}
	var current model.Schedule
	if err := global.KMA_DB.WithContext(ctx).Where("id = ? AND report_id = ?", input.ID, input.ReportID).First(&current).Error; err != nil {
		return schedule, normalizeNotFound(err)
	}
	schedule.ID = current.ID
	if err := global.KMA_DB.WithContext(ctx).Model(&current).Select("name", "spec", "timezone", "format", "parameters_json", "recipients_json", "run_as_user_id", "run_as_authority", "enabled", "next_run_at").Updates(&schedule).Error; err != nil {
		return schedule, err
	}
	return schedule, nil
}

func (s ReportService) DeleteSchedule(ctx context.Context, scheduleID uint) error {
	var schedule model.Schedule
	if err := global.KMA_DB.WithContext(ctx).First(&schedule, scheduleID).Error; err != nil {
		return normalizeNotFound(err)
	}
	permission, err := reportPermissionFor(ctx, global.KMA_DB, schedule.ReportID)
	if err != nil {
		return err
	}
	if !permission.CanSchedule {
		return ErrReportForbidden
	}
	return global.KMA_DB.WithContext(ctx).Delete(&schedule).Error
}

func (s ReportService) ListSchedules(ctx context.Context, input model.ScheduleSearch) ([]model.Schedule, int64, error) {
	input.NormalizePagination()
	if input.ReportID == 0 {
		return nil, 0, validationError("报表 ID 不合法")
	}
	permission, err := reportPermissionFor(ctx, global.KMA_DB, input.ReportID)
	if err != nil {
		return nil, 0, err
	}
	if !permission.CanSchedule {
		return nil, 0, ErrReportForbidden
	}
	db := global.KMA_DB.WithContext(ctx).Model(&model.Schedule{}).Where("report_id = ?", input.ReportID)
	var total int64
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Schedule
	limit, offset := input.PageInfo.LimitOffset()
	if err = db.Order("id DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func nextScheduleTime(spec, timezone string, from time.Time) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, fmt.Errorf("时区 %s 不合法", timezone)
	}
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	schedule, err := parser.Parse(spec)
	if err != nil {
		return time.Time{}, fmt.Errorf("Cron 表达式不合法: %w", err)
	}
	return schedule.Next(from.In(location)).UTC(), nil
}

func StartScheduler(ctx context.Context) {
	reportSchedulerOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(10 * time.Second)
			cleanupTicker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			defer cleanupTicker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					enqueueDueSchedules(ctx)
				case <-cleanupTicker.C:
					cleanupExpiredArtifacts(ctx)
				}
			}
		}()
	})
}

func enqueueDueSchedules(ctx context.Context) {
	if global.KMA_DB == nil {
		return
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	for processed := 0; processed < 100; processed++ {
		now := time.Now().UTC()
		candidateQuery := func() *gorm.DB {
			return db.Model(new(model.Schedule)).Where("enabled = ? AND next_run_at IS NOT NULL AND next_run_at <= ?", true, now)
		}
		var due int64
		if err := candidateQuery().Count(&due).Error; err != nil {
			logger.Bg().Mod("report").Err(err).Error("查询到期报表调度失败")
			return
		}
		if due == 0 {
			return
		}

		var schedule model.Schedule
		result := candidateQuery().Order("next_run_at ASC, id ASC").Limit(1).Find(&schedule)
		if result.Error != nil {
			logger.Bg().Mod("report").Err(result.Error).Error("查询到期报表调度失败")
			return
		}
		if result.RowsAffected == 0 {
			return
		}
		if err := enqueueSchedule(ctx, schedule, now); err != nil {
			logger.Bg().Mod("report").Err(err).Field("schedule_id", schedule.ID).Error("创建调度报表任务失败")
			return
		}
	}
}

func enqueueSchedule(ctx context.Context, schedule model.Schedule, now time.Time) error {
	var queued int64
	if err := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(&model.Run{}).Where("status = ?", model.RunStatusQueued).Count(&queued).Error; err != nil {
		return err
	}
	if queued >= int64(plugin.GetConfig().MaxQueuedExports) {
		return ErrReportBusy
	}
	next, err := nextScheduleTime(schedule.Spec, schedule.Timezone, now)
	if err != nil {
		return disableBrokenSchedule(ctx, schedule.ID, err)
	}
	systemCtx := datascope.WithSystem(ctx)
	enqueued := false
	err = global.KMA_DB.WithContext(systemCtx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&model.Schedule{}).Where("id = ? AND enabled = ? AND next_run_at = ?", schedule.ID, true, schedule.NextRunAt).
			Updates(map[string]any{"last_run_at": now, "next_run_at": next})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return nil
		}
		var report model.Report
		if err := tx.First(&report, schedule.ReportID).Error; err != nil {
			return err
		}
		if report.Status != model.ReportStatusEnabled || report.PublishedRevisionID == nil {
			return nil
		}
		key := fmt.Sprintf("schedule:%d:%d", schedule.ID, schedule.NextRunAt.Unix())
		run := model.Run{
			ReportID: report.ID, RevisionID: *report.PublishedRevisionID, Trigger: model.RunTriggerSchedule,
			Format: schedule.Format, Status: model.RunStatusQueued, ParametersJSON: schedule.ParametersJSON,
			RequestedBy: schedule.RunAsUserID, RequestedAuthority: schedule.RunAsAuthority,
			ScheduleID: &schedule.ID, IdempotencyKey: key,
		}
		if err := tx.Create(&run).Error; err != nil {
			var count int64
			if countErr := tx.Model(&model.Run{}).Where("idempotency_key = ?", key).Count(&count).Error; countErr == nil && count > 0 {
				return nil
			}
			return err
		}
		enqueued = true
		return nil
	})
	if err == nil && enqueued {
		wakeExportWorkers(1)
	}
	return err
}

func disableBrokenSchedule(ctx context.Context, scheduleID uint, reason error) error {
	logger.Bg().Mod("report").Err(reason).Field("schedule_id", scheduleID).Error("报表调度配置失效，已停用")
	return global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(&model.Schedule{}).Where("id = ?", scheduleID).Updates(map[string]any{"enabled": false, "next_run_at": nil}).Error
}

func cleanupExpiredArtifacts(ctx context.Context) {
	if global.KMA_DB == nil {
		return
	}
	var artifacts []model.Artifact
	systemCtx := datascope.WithSystem(ctx)
	if err := global.KMA_DB.WithContext(systemCtx).Unscoped().
		Where("deleted_at IS NOT NULL OR (expires_at IS NOT NULL AND expires_at < ?)", time.Now().UTC()).
		Limit(200).Find(&artifacts).Error; err != nil {
		logger.WithCtx(ctx).Mod("report").Err(err).Error("查询待清理报表产物失败")
		return
	}
	for _, artifact := range artifacts {
		if err := deleteArtifactObject(systemCtx, artifact); err != nil && !storageObjectMissing(err) {
			logger.WithCtx(ctx).Mod("report").Err(err).Field("storage_key", artifact.StorageKey).Error("清理报表产物失败")
			continue
		}
		if err := global.KMA_DB.WithContext(systemCtx).Unscoped().Delete(&artifact).Error; err != nil {
			logger.WithCtx(ctx).Mod("report").Err(err).Field("artifact_id", artifact.ID).Error("清理报表产物记录失败")
		}
	}
}

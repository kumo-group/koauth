package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (s ReportService) CreateExport(ctx context.Context, input model.CreateExport) (model.Run, error) {
	if input.ReportID == 0 {
		return model.Run{}, validationError("报表 ID 不合法")
	}
	input.Format = strings.ToLower(strings.TrimSpace(input.Format))
	if !isSupportedExportFormat(input.Format) {
		return model.Run{}, validationError("导出格式仅支持 csv、xlsx、xlsx_sheets 和 pdf")
	}
	permission, err := reportPermissionFor(ctx, global.KMA_DB, input.ReportID)
	if err != nil {
		return model.Run{}, err
	}
	if !permission.CanExport {
		return model.Run{}, ErrReportForbidden
	}
	var report model.Report
	if err = global.KMA_DB.WithContext(ctx).First(&report, input.ReportID).Error; err != nil {
		return model.Run{}, normalizeNotFound(err)
	}
	if report.Status != model.ReportStatusEnabled || report.PublishedRevisionID == nil {
		return model.Run{}, validationError("报表尚未发布或已停用")
	}
	var revision model.Revision
	if err = global.KMA_DB.WithContext(ctx).First(&revision, *report.PublishedRevisionID).Error; err != nil {
		return model.Run{}, normalizeNotFound(err)
	}
	var definition model.Definition
	if err = json.Unmarshal(revision.DefinitionJSON, &definition); err != nil {
		return model.Run{}, validationError("报表发布版本已损坏")
	}
	if err = validateRuntimeParameters(definition, input.Parameters); err != nil {
		return model.Run{}, err
	}
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil || identity.UserID == 0 {
		return model.Run{}, ErrReportForbidden
	}
	var active int64
	if err = global.KMA_DB.WithContext(ctx).Model(&model.Run{}).
		Where("requested_by = ? AND status IN ?", identity.UserID, []string{model.RunStatusQueued, model.RunStatusRunning}).Count(&active).Error; err != nil {
		return model.Run{}, err
	}
	if active >= int64(plugin.GetConfig().MaxExportsPerUser) {
		return model.Run{}, ErrReportBusy
	}
	var queued int64
	if err = global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Where("status = ?", model.RunStatusQueued).Count(&queued).Error; err != nil {
		return model.Run{}, err
	}
	if queued >= int64(plugin.GetConfig().MaxQueuedExports) {
		return model.Run{}, ErrReportBusy
	}
	payload, err := json.Marshal(input.Parameters)
	if err != nil {
		return model.Run{}, validationError("报表参数无法序列化")
	}
	idempotency := strings.TrimSpace(input.IdempotencyKey)
	if len(idempotency) > 64 {
		return model.Run{}, validationError("幂等键不能超过 64 个字符")
	}
	if idempotency == "" {
		idempotency = uuid.NewString()
	}
	idempotency = fmt.Sprintf("%d:%d:%s", identity.UserID, input.ReportID, idempotency)
	run := model.Run{
		ReportID: input.ReportID, RevisionID: *report.PublishedRevisionID,
		Trigger: model.RunTriggerManual, Format: input.Format, Status: model.RunStatusQueued,
		ParametersJSON: datatypes.JSON(payload), RequestedBy: identity.UserID,
		RequestedAuthority: identity.AuthorityID, IdempotencyKey: idempotency,
	}
	err = global.KMA_DB.WithContext(ctx).Create(&run).Error
	if err != nil {
		var existing model.Run
		if findErr := global.KMA_DB.WithContext(ctx).Where("idempotency_key = ?", idempotency).First(&existing).Error; findErr == nil {
			if existing.Status == model.RunStatusQueued {
				wakeExportWorkers(1)
			}
			return existing, nil
		}
		return model.Run{}, err
	}
	wakeExportWorkers(1)
	return run, nil
}

func (s ReportService) ListRuns(ctx context.Context, input model.RunSearch) ([]model.Run, int64, error) {
	input.NormalizePagination()
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return nil, 0, ErrReportForbidden
	}
	db := global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Preload("Artifact").Preload("Deliveries", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") })
	if input.ReportID != 0 {
		permission, err := reportPermissionFor(ctx, global.KMA_DB, input.ReportID)
		if err != nil {
			return nil, 0, err
		}
		if !permission.CanView {
			return nil, 0, ErrReportForbidden
		}
		db = db.Where("report_id = ?", input.ReportID)
		if !permission.CanManage {
			db = db.Where("requested_by = ?", identity.UserID)
		}
	} else if !identity.IsSystem && identity.AuthorityID != reportAdminAuthorityID {
		db = db.Where("requested_by = ?", identity.UserID)
	}
	if input.Status != "" {
		db = db.Where("status = ?", input.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var runs []model.Run
	limit, offset := input.PageInfo.LimitOffset()
	if err := db.Order("id DESC").Limit(limit).Offset(offset).Find(&runs).Error; err != nil {
		return nil, 0, err
	}
	return runs, total, nil
}

func (s ReportService) GetRun(ctx context.Context, runID uint) (model.Run, error) {
	var run model.Run
	if err := global.KMA_DB.WithContext(ctx).Preload("Artifact").Preload("Deliveries", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).First(&run, runID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return run, ErrRunNotFound
		}
		return run, err
	}
	permission, err := reportPermissionFor(ctx, global.KMA_DB, run.ReportID)
	if err != nil {
		return run, err
	}
	identity, _ := datascope.FromContext(ctx)
	if !permission.CanManage && (identity == nil || run.RequestedBy != identity.UserID) {
		return run, ErrReportForbidden
	}
	return run, nil
}

func (s ReportService) CancelRun(ctx context.Context, runID uint) error {
	run, err := s.GetRun(ctx, runID)
	if err != nil {
		return err
	}
	if run.Status == model.RunStatusSuccess || run.Status == model.RunStatusFailed || run.Status == model.RunStatusCanceled {
		return nil
	}
	result := global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Where("id = ? AND status IN ?", runID, []string{model.RunStatusQueued, model.RunStatusRunning}).Update("cancel_requested", true)
	if result.Error != nil {
		return result.Error
	}
	if run.Status == model.RunStatusQueued {
		now := time.Now().UTC()
		return global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Where("id = ? AND status = ?", runID, model.RunStatusQueued).
			Updates(map[string]any{"status": model.RunStatusCanceled, "finished_at": now, "error_reason": "canceled"}).Error
	}
	return nil
}

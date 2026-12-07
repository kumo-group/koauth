package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	reportConfig "github.com/kumo-group/koauth/plugin/report/config"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const reportConfigID uint = 1

var reportConfigReloaderOnce sync.Once

type ConfigService struct{}

func defaultReportConfig() model.ReportConfig {
	value := reportConfig.Default()
	return model.ReportConfig{
		KMA_MODEL:             pgorm.KMA_MODEL{ID: reportConfigID},
		Version:               1,
		ArtifactLocalPath:     value.ArtifactLocalPath,
		MaxBlocks:             value.MaxBlocks,
		MaxParameters:         value.MaxParameters,
		MaxGrants:             value.MaxGrants,
		PreviewRows:           value.PreviewRows,
		MaxExportRows:         value.MaxExportRows,
		MaxPDFRows:            value.MaxPDFRows,
		ExportWorkerEnabled:   value.ExportWorkerEnabled,
		DeliveryWorkerEnabled: value.DeliveryWorkerEnabled,
		MaxConcurrentExports:  value.MaxConcurrentExports,
		MaxExportsPerUser:     value.MaxExportsPerUser,
		MaxQueuedExports:      value.MaxQueuedExports,
		MaxSchedulesPerReport: value.MaxSchedulesPerReport,
		ExportTimeout:         value.ExportTimeout,
		ArtifactRetentionDays: value.ArtifactRetentionDays,
		MaxFileSizeMB:         value.MaxFileSizeMB,
	}
}

func reportRuntimeConfig(value model.ReportConfig) reportConfig.Config {
	return reportConfig.Config{
		ArtifactLocalPath:     value.ArtifactLocalPath,
		MaxBlocks:             value.MaxBlocks,
		MaxParameters:         value.MaxParameters,
		MaxGrants:             value.MaxGrants,
		PreviewRows:           value.PreviewRows,
		MaxExportRows:         value.MaxExportRows,
		MaxPDFRows:            value.MaxPDFRows,
		ExportWorkerEnabled:   value.ExportWorkerEnabled,
		DeliveryWorkerEnabled: value.DeliveryWorkerEnabled,
		MaxConcurrentExports:  value.MaxConcurrentExports,
		MaxExportsPerUser:     value.MaxExportsPerUser,
		MaxQueuedExports:      value.MaxQueuedExports,
		MaxSchedulesPerReport: value.MaxSchedulesPerReport,
		ExportTimeout:         value.ExportTimeout,
		ArtifactRetentionDays: value.ArtifactRetentionDays,
		MaxFileSizeMB:         value.MaxFileSizeMB,
	}.WithDefaults()
}

func reportConfigInput(value model.ReportConfig) model.UpdateReportConfig {
	return model.UpdateReportConfig{
		Version:               value.Version,
		ArtifactLocalPath:     value.ArtifactLocalPath,
		MaxBlocks:             value.MaxBlocks,
		MaxParameters:         value.MaxParameters,
		MaxGrants:             value.MaxGrants,
		PreviewRows:           value.PreviewRows,
		MaxExportRows:         value.MaxExportRows,
		MaxPDFRows:            value.MaxPDFRows,
		ExportWorkerEnabled:   value.ExportWorkerEnabled,
		DeliveryWorkerEnabled: value.DeliveryWorkerEnabled,
		MaxConcurrentExports:  value.MaxConcurrentExports,
		MaxExportsPerUser:     value.MaxExportsPerUser,
		MaxQueuedExports:      value.MaxQueuedExports,
		MaxSchedulesPerReport: value.MaxSchedulesPerReport,
		ExportTimeout:         value.ExportTimeout,
		ArtifactRetentionDays: value.ArtifactRetentionDays,
		MaxFileSizeMB:         value.MaxFileSizeMB,
	}
}

func (s ConfigService) Get(ctx context.Context) (model.ReportConfig, error) {
	if global.KMA_DB == nil {
		return model.ReportConfig{}, errors.New("数据库尚未初始化")
	}
	value := defaultReportConfig()
	if err := global.KMA_DB.WithContext(ctx).Where("id = ?", reportConfigID).FirstOrCreate(&value).Error; err != nil {
		return model.ReportConfig{}, err
	}
	if err := validateReportConfig(reportConfigInput(value)); err != nil {
		return model.ReportConfig{}, fmt.Errorf("数据库中的报表运行配置不合法: %w", err)
	}
	runtime := reportRuntimeConfig(value)
	if err := checkArtifactStorageConfig(ctx, runtime, false); err != nil {
		return model.ReportConfig{}, fmt.Errorf("数据库中的报表产物配置不合法: %w", err)
	}
	applyReportRuntimeConfig(runtime)
	return value, nil
}

func (s ConfigService) Update(ctx context.Context, input model.UpdateReportConfig) (model.ReportConfig, error) {
	if global.KMA_DB == nil {
		return model.ReportConfig{}, errors.New("数据库尚未初始化")
	}
	if err := validateReportConfig(input); err != nil {
		return model.ReportConfig{}, err
	}
	candidate := reportRuntimeConfig(model.ReportConfig{
		ArtifactLocalPath:     filepath.Clean(strings.TrimSpace(input.ArtifactLocalPath)),
		MaxBlocks:             input.MaxBlocks,
		MaxParameters:         input.MaxParameters,
		MaxGrants:             input.MaxGrants,
		PreviewRows:           input.PreviewRows,
		MaxExportRows:         input.MaxExportRows,
		MaxPDFRows:            input.MaxPDFRows,
		ExportWorkerEnabled:   input.ExportWorkerEnabled,
		DeliveryWorkerEnabled: input.DeliveryWorkerEnabled,
		MaxConcurrentExports:  input.MaxConcurrentExports,
		MaxExportsPerUser:     input.MaxExportsPerUser,
		MaxQueuedExports:      input.MaxQueuedExports,
		MaxSchedulesPerReport: input.MaxSchedulesPerReport,
		ExportTimeout:         input.ExportTimeout,
		ArtifactRetentionDays: input.ArtifactRetentionDays,
		MaxFileSizeMB:         input.MaxFileSizeMB,
	})
	if err := checkArtifactStorageConfig(ctx, candidate, false); err != nil {
		return model.ReportConfig{}, validationError(err.Error())
	}
	var updated model.ReportConfig
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.ReportConfig
		if err := tx.Where("id = ?", reportConfigID).First(&current).Error; err != nil {
			return err
		}
		if current.Version != input.Version {
			return ErrReportConfigConflict
		}
		if isLocalArtifactStorage() && filepath.Clean(current.ArtifactLocalPath) != candidate.ArtifactLocalPath {
			if err := tx.WithContext(datascope.WithSystem(ctx)).Model(&model.Artifact{}).
				Where("storage_root = '' OR storage_root IS NULL").
				Update("storage_root", filepath.Clean(current.ArtifactLocalPath)).Error; err != nil {
				return err
			}
		}
		updates := map[string]any{
			"artifact_local_path":      candidate.ArtifactLocalPath,
			"max_blocks":               candidate.MaxBlocks,
			"max_parameters":           candidate.MaxParameters,
			"max_grants":               candidate.MaxGrants,
			"preview_rows":             candidate.PreviewRows,
			"max_export_rows":          candidate.MaxExportRows,
			"max_pdf_rows":             candidate.MaxPDFRows,
			"export_worker_enabled":    candidate.ExportWorkerEnabled,
			"delivery_worker_enabled":  candidate.DeliveryWorkerEnabled,
			"max_concurrent_exports":   candidate.MaxConcurrentExports,
			"max_exports_per_user":     candidate.MaxExportsPerUser,
			"max_queued_exports":       candidate.MaxQueuedExports,
			"max_schedules_per_report": candidate.MaxSchedulesPerReport,
			"export_timeout":           candidate.ExportTimeout,
			"artifact_retention_days":  candidate.ArtifactRetentionDays,
			"max_file_size_mb":         candidate.MaxFileSizeMB,
			"version":                  gorm.Expr("version + 1"),
		}
		result := tx.Model(&model.ReportConfig{}).
			Where("id = ? AND version = ?", reportConfigID, input.Version).
			Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrReportConfigConflict
		}
		return tx.Where("id = ?", reportConfigID).First(&updated).Error
	})
	if err != nil {
		return model.ReportConfig{}, err
	}
	applyReportRuntimeConfig(reportRuntimeConfig(updated))
	return updated, nil
}

func applyReportRuntimeConfig(runtime reportConfig.Config) {
	previous := plugin.GetConfig()
	plugin.SetConfig(runtime)
	if runtime.ExportWorkerEnabled && (!previous.ExportWorkerEnabled || runtime.MaxConcurrentExports > previous.MaxConcurrentExports) {
		wakeExportWorkers(runtime.MaxConcurrentExports)
	}
	if runtime.DeliveryWorkerEnabled && !previous.DeliveryWorkerEnabled {
		wakeDeliveryWorker()
	}
}

func (s ConfigService) Load(ctx context.Context) error {
	value, err := s.Get(ctx)
	if err != nil || !isLocalArtifactStorage() {
		return err
	}
	return global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(&model.Artifact{}).
		Where("storage_root = '' OR storage_root IS NULL").
		Update("storage_root", filepath.Clean(value.ArtifactLocalPath)).Error
}

func (s ConfigService) StartReloader(ctx context.Context) {
	reportConfigReloaderOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(reportWorkerFallbackInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if _, err := s.Get(ctx); err != nil {
						logger.WithCtx(ctx).Mod("report").Err(err).Error("同步报表运行配置失败")
					}
				}
			}
		}()
	})
}

func validateReportConfig(input model.UpdateReportConfig) error {
	path := strings.TrimSpace(input.ArtifactLocalPath)
	if path == "" || len(path) > 512 {
		return validationError("本地产物目录不能为空且不能超过 512 个字符")
	}
	cleanPath := filepath.Clean(path)
	if cleanPath == "." || cleanPath == string(filepath.Separator) {
		return validationError("本地产物目录不能是当前工作目录或文件系统根目录")
	}
	absolutePath, pathErr := filepath.Abs(cleanPath)
	workingDirectory, workingDirectoryErr := os.Getwd()
	if pathErr == nil && workingDirectoryErr == nil {
		relative, relativeErr := filepath.Rel(absolutePath, workingDirectory)
		if relativeErr == nil && (relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))) {
			return validationError("本地产物目录不能是服务工作目录或其上级目录")
		}
	}
	checks := []struct {
		value int
		min   int
		max   int
		name  string
	}{
		{input.MaxBlocks, 1, 100, "单个报表区块数"},
		{input.MaxParameters, 1, 200, "单个报表参数数"},
		{input.MaxGrants, 1, 500, "单个报表授权角色数"},
		{input.PreviewRows, 1, 5000, "预览行数"},
		{input.MaxExportRows, 1, 1000000, "最大导出行数"},
		{input.MaxPDFRows, 1, 100000, "最大 PDF 行数"},
		{input.MaxConcurrentExports, 1, maxExportWorkerSlots, "全局导出并发数"},
		{input.MaxExportsPerUser, 1, 20, "单用户导出并发数"},
		{input.MaxQueuedExports, 1, 10000, "导出队列长度"},
		{input.MaxSchedulesPerReport, 1, 500, "单个报表调度数"},
		{input.ExportTimeout, 30, 3600, "导出超时时间"},
		{input.ArtifactRetentionDays, 1, 365, "产物保留天数"},
		{input.MaxFileSizeMB, 1, 1024, "最大文件大小"},
	}
	for _, check := range checks {
		if check.value < check.min || check.value > check.max {
			return validationError(fmt.Sprintf("%s超出允许范围", check.name))
		}
	}
	if input.MaxPDFRows > input.MaxExportRows {
		return validationError("最大 PDF 行数不能超过最大导出行数")
	}
	return nil
}

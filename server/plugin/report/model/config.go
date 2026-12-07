package model

import "github.com/kumo-group/koauth/pkg/gorm"

// ReportConfig stores the singleton runtime limits for the Report plugin.
type ReportConfig struct {
	gorm.KMA_MODEL
	Version               uint64 `json:"version" gorm:"not null;default:1"`
	ArtifactLocalPath     string `json:"artifactLocalPath" gorm:"size:512;not null"`
	MaxBlocks             int    `json:"maxBlocks" gorm:"not null"`
	MaxParameters         int    `json:"maxParameters" gorm:"not null"`
	MaxGrants             int    `json:"maxGrants" gorm:"not null"`
	PreviewRows           int    `json:"previewRows" gorm:"not null"`
	MaxExportRows         int    `json:"maxExportRows" gorm:"not null"`
	MaxPDFRows            int    `json:"maxPDFRows" gorm:"column:max_pdf_rows;not null"`
	ExportWorkerEnabled   bool   `json:"exportWorkerEnabled" gorm:"column:export_worker_enabled;not null;default:true"`
	DeliveryWorkerEnabled bool   `json:"deliveryWorkerEnabled" gorm:"column:delivery_worker_enabled;not null;default:true"`
	MaxConcurrentExports  int    `json:"maxConcurrentExports" gorm:"not null"`
	MaxExportsPerUser     int    `json:"maxExportsPerUser" gorm:"not null"`
	MaxQueuedExports      int    `json:"maxQueuedExports" gorm:"not null"`
	MaxSchedulesPerReport int    `json:"maxSchedulesPerReport" gorm:"not null"`
	ExportTimeout         int    `json:"exportTimeout" gorm:"not null"`
	ArtifactRetentionDays int    `json:"artifactRetentionDays" gorm:"not null"`
	MaxFileSizeMB         int    `json:"maxFileSizeMB" gorm:"column:max_file_size_mb;not null"`
}

func (ReportConfig) TableName() string { return "kma_report_configs" }

package model

type UpdateReportConfig struct {
	Version               uint64 `json:"version"`
	ArtifactLocalPath     string `json:"artifactLocalPath"`
	MaxBlocks             int    `json:"maxBlocks"`
	MaxParameters         int    `json:"maxParameters"`
	MaxGrants             int    `json:"maxGrants"`
	PreviewRows           int    `json:"previewRows"`
	MaxExportRows         int    `json:"maxExportRows"`
	MaxPDFRows            int    `json:"maxPDFRows"`
	ExportWorkerEnabled   bool   `json:"exportWorkerEnabled"`
	DeliveryWorkerEnabled bool   `json:"deliveryWorkerEnabled"`
	MaxConcurrentExports  int    `json:"maxConcurrentExports"`
	MaxExportsPerUser     int    `json:"maxExportsPerUser"`
	MaxQueuedExports      int    `json:"maxQueuedExports"`
	MaxSchedulesPerReport int    `json:"maxSchedulesPerReport"`
	ExportTimeout         int    `json:"exportTimeout"`
	ArtifactRetentionDays int    `json:"artifactRetentionDays"`
	MaxFileSizeMB         int    `json:"maxFileSizeMB"`
}

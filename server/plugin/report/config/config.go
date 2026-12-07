package config

type Config struct {
	ArtifactLocalPath     string
	MaxBlocks             int
	MaxParameters         int
	MaxGrants             int
	PreviewRows           int
	MaxExportRows         int
	MaxPDFRows            int
	ExportWorkerEnabled   bool
	DeliveryWorkerEnabled bool
	MaxConcurrentExports  int
	MaxExportsPerUser     int
	MaxQueuedExports      int
	MaxSchedulesPerReport int
	ExportTimeout         int
	ArtifactRetentionDays int
	MaxFileSizeMB         int
}

func Default() Config {
	return Config{
		ExportWorkerEnabled:   true,
		DeliveryWorkerEnabled: true,
	}.WithDefaults()
}

func (c Config) WithDefaults() Config {
	if c.ArtifactLocalPath == "" {
		c.ArtifactLocalPath = "uploads/report-artifacts"
	}
	if c.MaxBlocks <= 0 {
		c.MaxBlocks = 20
	}
	if c.MaxParameters <= 0 {
		c.MaxParameters = 50
	}
	if c.MaxGrants <= 0 {
		c.MaxGrants = 100
	}
	if c.PreviewRows <= 0 {
		c.PreviewRows = 500
	}
	if c.MaxExportRows <= 0 {
		c.MaxExportRows = 100000
	}
	if c.MaxPDFRows <= 0 {
		c.MaxPDFRows = 10000
	}
	if c.MaxPDFRows > c.MaxExportRows {
		c.MaxPDFRows = c.MaxExportRows
	}
	if c.MaxConcurrentExports <= 0 {
		c.MaxConcurrentExports = 4
	}
	if c.MaxExportsPerUser <= 0 {
		c.MaxExportsPerUser = 2
	}
	if c.MaxQueuedExports <= 0 {
		c.MaxQueuedExports = 1000
	}
	if c.MaxSchedulesPerReport <= 0 {
		c.MaxSchedulesPerReport = 50
	}
	if c.ExportTimeout <= 0 {
		c.ExportTimeout = 600
	}
	if c.ArtifactRetentionDays <= 0 {
		c.ArtifactRetentionDays = 7
	}
	if c.MaxFileSizeMB <= 0 {
		c.MaxFileSizeMB = 100
	}
	return c
}

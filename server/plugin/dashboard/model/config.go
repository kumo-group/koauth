package model

import "github.com/kumo-group/koauth/pkg/gorm"

// DashboardConfig stores the singleton runtime limits for the Dashboard plugin.
type DashboardConfig struct {
	gorm.KMA_MODEL
	Version              uint64 `json:"version" gorm:"not null;default:1"`
	MaxPanels            int    `json:"maxPanels" gorm:"not null"`
	MaxVariables         int    `json:"maxVariables" gorm:"not null"`
	MaxGrants            int    `json:"maxGrants" gorm:"not null"`
	MinRefreshInterval   int    `json:"minRefreshInterval" gorm:"not null"`
	DashboardTimeout     int    `json:"dashboardTimeout" gorm:"not null"`
	MaxPanelConcurrency  int    `json:"maxPanelConcurrency" gorm:"not null"`
	MaxConcurrentQueries int    `json:"maxConcurrentQueries" gorm:"not null"`
	MaxConcurrentRuns    int    `json:"maxConcurrentRunsPerUser" gorm:"column:max_concurrent_runs_per_user;not null"`
	MaxPanelResultRows   int    `json:"maxPanelResultRows" gorm:"not null"`
}

func (DashboardConfig) TableName() string { return "kma_dashboard_configs" }

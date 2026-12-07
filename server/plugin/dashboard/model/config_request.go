package model

type UpdateDashboardConfig struct {
	Version                  uint64 `json:"version"`
	MaxPanels                int    `json:"maxPanels"`
	MaxVariables             int    `json:"maxVariables"`
	MaxGrants                int    `json:"maxGrants"`
	MinRefreshInterval       int    `json:"minRefreshInterval"`
	DashboardTimeout         int    `json:"dashboardTimeout"`
	MaxPanelConcurrency      int    `json:"maxPanelConcurrency"`
	MaxConcurrentQueries     int    `json:"maxConcurrentQueries"`
	MaxConcurrentRunsPerUser int    `json:"maxConcurrentRunsPerUser"`
	MaxPanelResultRows       int    `json:"maxPanelResultRows"`
}

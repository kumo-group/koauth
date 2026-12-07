package config

type Config struct {
	MaxPanels            int `mapstructure:"max-panels" json:"maxPanels" yaml:"max-panels"`
	MaxVariables         int `mapstructure:"max-variables" json:"maxVariables" yaml:"max-variables"`
	MaxGrants            int `mapstructure:"max-grants" json:"maxGrants" yaml:"max-grants"`
	MinRefreshInterval   int `mapstructure:"min-refresh-interval" json:"minRefreshInterval" yaml:"min-refresh-interval"`
	DashboardTimeout     int `mapstructure:"dashboard-timeout" json:"dashboardTimeout" yaml:"dashboard-timeout"`
	MaxPanelConcurrency  int `mapstructure:"max-panel-concurrency" json:"maxPanelConcurrency" yaml:"max-panel-concurrency"`
	MaxConcurrentQueries int `mapstructure:"max-concurrent-queries" json:"maxConcurrentQueries" yaml:"max-concurrent-queries"`
	MaxConcurrentRuns    int `mapstructure:"max-concurrent-runs-per-user" json:"maxConcurrentRunsPerUser" yaml:"max-concurrent-runs-per-user"`
	MaxPanelResultRows   int `mapstructure:"max-panel-result-rows" json:"maxPanelResultRows" yaml:"max-panel-result-rows"`
}

const (
	DefaultMaxPanels            = 30
	DefaultMaxVariables         = 20
	DefaultMaxGrants            = 100
	DefaultMinRefreshInterval   = 15
	DefaultDashboardTimeout     = 60
	DefaultMaxPanelConcurrency  = 6
	DefaultMaxConcurrentQueries = 32
	DefaultMaxConcurrentRuns    = 2
	DefaultMaxPanelResultRows   = 2000
)

func (c Config) WithDefaults() Config {
	if c.MaxPanels <= 0 {
		c.MaxPanels = DefaultMaxPanels
	}
	if c.MaxVariables <= 0 {
		c.MaxVariables = DefaultMaxVariables
	}
	if c.MaxGrants <= 0 {
		c.MaxGrants = DefaultMaxGrants
	}
	if c.MinRefreshInterval <= 0 {
		c.MinRefreshInterval = DefaultMinRefreshInterval
	}
	if c.DashboardTimeout <= 0 {
		c.DashboardTimeout = DefaultDashboardTimeout
	}
	if c.MaxPanelConcurrency <= 0 {
		c.MaxPanelConcurrency = DefaultMaxPanelConcurrency
	}
	if c.MaxConcurrentQueries <= 0 {
		c.MaxConcurrentQueries = DefaultMaxConcurrentQueries
	}
	if c.MaxConcurrentRuns <= 0 {
		c.MaxConcurrentRuns = DefaultMaxConcurrentRuns
	}
	if c.MaxPanelResultRows <= 0 {
		c.MaxPanelResultRows = DefaultMaxPanelResultRows
	}
	return c
}

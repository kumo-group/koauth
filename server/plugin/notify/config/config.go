package config

const MaxWorkerConcurrency = 64

// Config notify 插件的运行配置。默认值同时作为 kma_notify_configs 单行记录的初始值。
type Config struct {
	MaxReceiversPerMessage    int    `mapstructure:"max-receivers-per-message" json:"maxReceiversPerMessage" yaml:"max-receivers-per-message"`
	MaxAttempts               int    `mapstructure:"max-attempts" json:"maxAttempts" yaml:"max-attempts"`
	LeaseSeconds              int    `mapstructure:"lease-seconds" json:"leaseSeconds" yaml:"lease-seconds"`
	DeliveryTimeout           int    `mapstructure:"delivery-timeout" json:"deliveryTimeout" yaml:"delivery-timeout"`
	WorkerConcurrency         int    `mapstructure:"worker-concurrency" json:"workerConcurrency" yaml:"worker-concurrency"`
	DeliveryWorkerEnabled     bool   `mapstructure:"delivery-worker-enabled" json:"deliveryWorkerEnabled" yaml:"delivery-worker-enabled"`
	InboxRetentionDays        int    `mapstructure:"inbox-retention-days" json:"inboxRetentionDays" yaml:"inbox-retention-days"`
	SuppressWindowMinutes     int    `mapstructure:"suppress-window-minutes" json:"suppressWindowMinutes" yaml:"suppress-window-minutes"`
	DefaultQuietStart         string `mapstructure:"default-quiet-start" json:"defaultQuietStart" yaml:"default-quiet-start"`
	DefaultQuietEnd           string `mapstructure:"default-quiet-end" json:"defaultQuietEnd" yaml:"default-quiet-end"`
	DefaultTimezone           string `mapstructure:"default-timezone" json:"defaultTimezone" yaml:"default-timezone"`
	WebhookHostWhitelist      string `mapstructure:"webhook-host-whitelist" json:"webhookHostWhitelist" yaml:"webhook-host-whitelist"`
	WebhookDenyPrivateNetwork bool   `mapstructure:"webhook-deny-private-network" json:"webhookDenyPrivateNetwork" yaml:"webhook-deny-private-network"`
}

func Default() Config {
	return Config{
		DeliveryWorkerEnabled: true,
	}.WithDefaults()
}

// WithDefaults 用默认值补齐未配置项。所有上限都必须有兜底，避免 0 值被当成"不限制"。
func (c Config) WithDefaults() Config {
	if c.MaxReceiversPerMessage <= 0 {
		c.MaxReceiversPerMessage = 500
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 5
	}
	if c.LeaseSeconds <= 0 {
		c.LeaseSeconds = 120
	}
	if c.DeliveryTimeout <= 0 {
		c.DeliveryTimeout = 30
	}
	if c.WorkerConcurrency <= 0 {
		c.WorkerConcurrency = 4
	} else if c.WorkerConcurrency > MaxWorkerConcurrency {
		c.WorkerConcurrency = MaxWorkerConcurrency
	}
	if c.InboxRetentionDays <= 0 {
		c.InboxRetentionDays = 90
	}
	if c.SuppressWindowMinutes < 0 {
		c.SuppressWindowMinutes = 0
	}
	if c.SuppressWindowMinutes == 0 {
		c.SuppressWindowMinutes = 5
	}
	if c.DefaultTimezone == "" {
		c.DefaultTimezone = "Asia/Shanghai"
	}
	return c
}

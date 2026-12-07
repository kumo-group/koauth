package model

import "github.com/kumo-group/koauth/pkg/gorm"

// NotifyConfig 单行运行限制，与 dashboard / report 的做法一致：
// 单行记录 + 版本号，保存后本实例立即生效，其他实例按版本轮询同步。
type NotifyConfig struct {
	gorm.KMA_MODEL
	Version                   uint64 `json:"version" gorm:"not null;default:1"`
	MaxReceiversPerMessage    int    `json:"maxReceiversPerMessage" gorm:"not null"`
	MaxAttempts               int    `json:"maxAttempts" gorm:"not null"`
	LeaseSeconds              int    `json:"leaseSeconds" gorm:"not null"`
	DeliveryTimeout           int    `json:"deliveryTimeout" gorm:"not null"`
	WorkerConcurrency         int    `json:"workerConcurrency" gorm:"not null"`
	DeliveryWorkerEnabled     bool   `json:"deliveryWorkerEnabled" gorm:"column:delivery_worker_enabled;not null;default:true"`
	InboxRetentionDays        int    `json:"inboxRetentionDays" gorm:"not null"`
	SuppressWindowMinutes     int    `json:"suppressWindowMinutes" gorm:"not null"`
	DefaultQuietStart         string `json:"defaultQuietStart" gorm:"size:5"`
	DefaultQuietEnd           string `json:"defaultQuietEnd" gorm:"size:5"`
	DefaultTimezone           string `json:"defaultTimezone" gorm:"size:64;not null"`
	WebhookHostWhitelist      string `json:"webhookHostWhitelist" gorm:"size:2048;comment:逗号分隔,空表示禁止出网"`
	WebhookDenyPrivateNetwork bool   `json:"webhookDenyPrivateNetwork" gorm:"not null"`
}

func (NotifyConfig) TableName() string { return "kma_notify_configs" }

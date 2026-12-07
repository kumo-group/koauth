package model

import (
	"time"

	"github.com/kumo-group/koauth/model/common"
)

// ChannelInput 通道配置创建与更新入参。
// 密钥类字段留空表示"不修改"，避免脱敏回显后被空值覆盖。
type ChannelInput struct {
	ID              uint   `json:"ID" form:"ID"`
	Code            string `json:"code" form:"code" binding:"required"`
	Name            string `json:"name" form:"name" binding:"required"`
	Type            string `json:"type" form:"type" binding:"required"`
	Provider        string `json:"provider" form:"provider"`
	Endpoint        string `json:"endpoint" form:"endpoint"`
	Secret          string `json:"secret" form:"secret"`
	AccessKeyID     string `json:"accessKeyID" form:"accessKeyID"`
	AccessKeySecret string `json:"accessKeySecret" form:"accessKeySecret"`
	SignName        string `json:"signName" form:"signName"`
	TemplateID      string `json:"templateID" form:"templateID"`
	Region          string `json:"region" form:"region"`
	SDKAppID        string `json:"sdkAppID" form:"sdkAppID"`
	Enabled         bool   `json:"enabled" form:"enabled"`
	RateLimitPerMin int    `json:"rateLimitPerMin" form:"rateLimitPerMin"`
	IsDefault       bool   `json:"isDefault" form:"isDefault"`
	Remark          string `json:"remark" form:"remark"`
}

// ChannelSearch 通道列表查询
type ChannelSearch struct {
	Type    string `json:"type" form:"type"`
	Enabled *bool  `json:"enabled" form:"enabled"`
	common.PageInfo
}

// ChannelTest 通道连通性测试
type ChannelTest struct {
	Code     string `json:"code" form:"code" binding:"required"`
	Receiver string `json:"receiver" form:"receiver"`
	Content  string `json:"content" form:"content"`
}

// PreferenceItem 单条偏好设置
type PreferenceItem struct {
	Category string `json:"category" form:"category" binding:"required"`
	Channel  string `json:"channel" form:"channel" binding:"required"`
	Enabled  bool   `json:"enabled" form:"enabled"`
}

// PreferenceUpdate 我的通知偏好与免打扰
type PreferenceUpdate struct {
	Items        []PreferenceItem `json:"items" form:"items"`
	QuietEnabled bool             `json:"quietEnabled" form:"quietEnabled"`
	QuietStart   string           `json:"quietStart" form:"quietStart"`
	QuietEnd     string           `json:"quietEnd" form:"quietEnd"`
	Timezone     string           `json:"timezone" form:"timezone"`
}

// DeliverySearch 投递审计查询
type DeliverySearch struct {
	MessageID uint       `json:"messageID" form:"messageID"`
	Channel   string     `json:"channel" form:"channel"`
	Status    string     `json:"status" form:"status"`
	Receiver  string     `json:"receiver" form:"receiver"`
	StartAt   *time.Time `json:"startAt" form:"startAt"`
	EndAt     *time.Time `json:"endAt" form:"endAt"`
	common.PageInfo
}

// DeliveryResend 手工重发
type DeliveryResend struct {
	IDs []uint `json:"IDs" form:"IDs" binding:"required"`
}

// ConfigInput 运行配置更新
type ConfigInput struct {
	MaxReceiversPerMessage    int    `json:"maxReceiversPerMessage" form:"maxReceiversPerMessage"`
	MaxAttempts               int    `json:"maxAttempts" form:"maxAttempts"`
	LeaseSeconds              int    `json:"leaseSeconds" form:"leaseSeconds"`
	DeliveryTimeout           int    `json:"deliveryTimeout" form:"deliveryTimeout"`
	WorkerConcurrency         int    `json:"workerConcurrency" form:"workerConcurrency"`
	DeliveryWorkerEnabled     bool   `json:"deliveryWorkerEnabled" form:"deliveryWorkerEnabled"`
	InboxRetentionDays        int    `json:"inboxRetentionDays" form:"inboxRetentionDays"`
	SuppressWindowMinutes     int    `json:"suppressWindowMinutes" form:"suppressWindowMinutes"`
	DefaultQuietStart         string `json:"defaultQuietStart" form:"defaultQuietStart"`
	DefaultQuietEnd           string `json:"defaultQuietEnd" form:"defaultQuietEnd"`
	DefaultTimezone           string `json:"defaultTimezone" form:"defaultTimezone"`
	WebhookHostWhitelist      string `json:"webhookHostWhitelist" form:"webhookHostWhitelist"`
	WebhookDenyPrivateNetwork bool   `json:"webhookDenyPrivateNetwork" form:"webhookDenyPrivateNetwork"`
}

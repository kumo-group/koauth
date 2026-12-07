package model

import (
	"time"

	"github.com/kumo-group/koauth/pkg/gorm"
)

// Delivery 一条消息对某个接收人在某个通道上的投递记录。
// channel = inapp 的记录同时就是站内信收件箱条目，read_at 即已读时间。
type Delivery struct {
	gorm.KMA_MODEL
	MessageID    uint       `json:"messageID" gorm:"not null;uniqueIndex:idx_notify_delivery_unique;index;comment:所属消息"`
	Channel      string     `json:"channel" gorm:"size:32;not null;uniqueIndex:idx_notify_delivery_unique;comment:投递通道"`
	ReceiverKey  string     `json:"receiverKey" gorm:"size:191;not null;uniqueIndex:idx_notify_delivery_unique;comment:接收人去重键"`
	ReceiverType string     `json:"receiverType" gorm:"size:32;not null;comment:接收人类型"`
	ReceiverID   uint       `json:"receiverID" gorm:"not null;default:0;index:idx_notify_inbox;comment:接收人用户ID"`
	ReceiverAddr string     `json:"receiverAddr" gorm:"size:512;comment:邮箱/手机号/webhook地址"`
	ChannelCode  string     `json:"channelCode" gorm:"size:128;comment:通道配置编码"`
	Status       string     `json:"status" gorm:"size:16;not null;index:idx_notify_claim;comment:投递状态"`
	Attempt      int        `json:"attempt" gorm:"not null;default:0;comment:已尝试次数"`
	NextRetryAt  *time.Time `json:"nextRetryAt" gorm:"index:idx_notify_claim;comment:下次重试时间"`
	LeaseOwner   string     `json:"-" gorm:"size:128;index;comment:租约持有者"`
	LeaseUntil   *time.Time `json:"-" gorm:"index;comment:租约到期时间"`
	SentAt       *time.Time `json:"sentAt" gorm:"comment:投递成功时间"`
	ReadAt       *time.Time `json:"readAt" gorm:"index:idx_notify_inbox;comment:站内信已读时间"`
	RecalledAt   *time.Time `json:"recalledAt" gorm:"index;comment:撤回时间"`
	Error        string     `json:"error" gorm:"size:1024;comment:失败原因"`
}

func (Delivery) TableName() string { return "kma_notify_deliveries" }

// Preference 用户按分类与通道的接收偏好。未配置时按运行配置默认策略。
//
// Enabled 刻意不加 gorm default 标签：GORM 会在插入时跳过带 default 的零值字段，
// 让数据库默认值生效，那样"显式关闭某通道"会被静默写成开启。
type Preference struct {
	gorm.KMA_MODEL
	UserID   uint   `json:"userID" gorm:"not null;uniqueIndex:idx_notify_pref_unique;comment:用户ID"`
	Category string `json:"category" gorm:"size:32;not null;uniqueIndex:idx_notify_pref_unique;comment:消息分类"`
	Channel  string `json:"channel" gorm:"size:32;not null;uniqueIndex:idx_notify_pref_unique;comment:投递通道"`
	Enabled  bool   `json:"enabled" gorm:"not null;comment:是否接收"`
}

func (Preference) TableName() string { return "kma_notify_preferences" }

// QuietHours 用户级免打扰时段。免打扰只延迟外发通道，inapp 不受影响。
type QuietHours struct {
	gorm.KMA_MODEL
	UserID   uint   `json:"userID" gorm:"not null;uniqueIndex;comment:用户ID"`
	Enabled  bool   `json:"enabled" gorm:"not null;default:false;comment:是否开启免打扰"`
	Start    string `json:"start" gorm:"size:5;comment:开始时间 HH:MM"`
	End      string `json:"end" gorm:"size:5;comment:结束时间 HH:MM"`
	Timezone string `json:"timezone" gorm:"size:64;not null;default:Asia/Shanghai;comment:时区"`
}

func (QuietHours) TableName() string { return "kma_notify_quiet_hours" }

// ChannelConfig 通道配置。同一 type 可以有多个实例，例如多个企微群各一个 webhook。
type ChannelConfig struct {
	gorm.KMA_MODEL
	Code              string     `json:"code" gorm:"size:128;not null;uniqueIndex;comment:通道编码"`
	Name              string     `json:"name" gorm:"size:128;not null;comment:通道名称"`
	Type              string     `json:"type" gorm:"size:32;not null;index;comment:通道类型"`
	Provider          string     `json:"provider" gorm:"size:32;comment:厂商:dingtalk/wecom/feishu/aliyun/tencent"`
	Endpoint          string     `json:"endpoint" gorm:"size:1024;comment:webhook地址或服务端点"`
	Secret            string     `json:"-" gorm:"size:1024;comment:加签密钥,加密存储"`
	AccessKeyID       string     `json:"-" gorm:"size:512;comment:访问密钥ID,加密存储"`
	AccessKeySecret   string     `json:"-" gorm:"size:1024;comment:访问密钥,加密存储"`
	SignName          string     `json:"signName" gorm:"size:128;comment:短信签名"`
	TemplateID        string     `json:"templateID" gorm:"size:128;comment:短信模板ID"`
	Region            string     `json:"region" gorm:"size:64;comment:地域"`
	SDKAppID          string     `json:"sdkAppID" gorm:"size:64;comment:腾讯云短信应用ID"`
	Enabled           bool       `json:"enabled" gorm:"not null;index;comment:是否启用"`
	RateLimitPerMin   int        `json:"rateLimitPerMin" gorm:"not null;default:0;comment:每分钟发送上限,0为不限"`
	IsDefault         bool       `json:"isDefault" gorm:"not null;default:false;comment:是否为该类型默认通道"`
	Remark            string     `json:"remark" gorm:"size:512;comment:备注"`
	LastTestedAt      *time.Time `json:"lastTestedAt" gorm:"comment:最近一次连通性测试时间"`
	LastTestSucceeded bool       `json:"lastTestSucceeded" gorm:"not null;default:false;comment:最近一次测试是否成功"`
}

func (ChannelConfig) TableName() string { return "kma_notify_channels" }

// AllModels 供 AutoMigrate 与测试建表使用
func AllModels() []any {
	return []any{
		new(Template),
		new(Message),
		new(Delivery),
		new(Preference),
		new(QuietHours),
		new(ChannelConfig),
		new(NotifyConfig),
	}
}

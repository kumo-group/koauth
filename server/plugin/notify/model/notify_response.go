package model

import (
	"time"
)

// InboxItem 站内信列表项，投递记录与消息正文的合并视图
type InboxItem struct {
	ID           uint       `json:"ID"`
	MessageID    uint       `json:"messageID"`
	Category     string     `json:"category"`
	TemplateCode string     `json:"templateCode"`
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	Link         string     `json:"link"`
	Priority     string     `json:"priority"`
	SenderID     uint       `json:"senderID"`
	BizType      string     `json:"bizType"`
	BizID        string     `json:"bizID"`
	ReadAt       *time.Time `json:"readAt"`
	RecalledAt   *time.Time `json:"recalledAt"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// UnreadCount 未读数，总数加分类分组，供菜单角标消费
type UnreadCount struct {
	Total      int64            `json:"total"`
	Categories map[string]int64 `json:"categories"`
}

// RenderedPreview 模板渲染预览结果
type RenderedPreview struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// TemplateTestChannel 模板测试可选择的已启用通道配置
type TemplateTestChannel struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Provider string `json:"provider"`
}

// TemplateTestForm 模板测试弹窗所需的动态表单定义
type TemplateTestForm struct {
	ID          uint                  `json:"ID"`
	Name        string                `json:"name"`
	ChannelCode string                `json:"channelCode"`
	Channel     string                `json:"channel"`
	Channels    []TemplateTestChannel `json:"channels"`
	Vars        []TemplateVar         `json:"vars"`
}

// RecallResult 撤回结果，如实告知哪些已经无法收回
type RecallResult struct {
	MessageID        uint  `json:"messageID"`
	InAppRecalled    int64 `json:"inAppRecalled"`
	InAppAlreadyRead int64 `json:"inAppAlreadyRead"`
	OutboundStopped  int64 `json:"outboundStopped"`
	OutboundSent     int64 `json:"outboundSent"`
}

// SendResult 发送结果
type SendResult struct {
	MessageID  uint `json:"messageID"`
	Deliveries int  `json:"deliveries"`
	Duplicated bool `json:"duplicated"`
	Suppressed int  `json:"suppressed"`
}

// ChannelView 通道配置的对外视图，密钥字段一律脱敏
type ChannelView struct {
	ChannelConfig
	SecretMasked          string `json:"secretMasked"`
	AccessKeyIDMasked     string `json:"accessKeyIDMasked"`
	AccessKeySecretMasked string `json:"accessKeySecretMasked"`
}

// PreferenceView 我的通知偏好
type PreferenceView struct {
	Items        []Preference `json:"items"`
	QuietEnabled bool         `json:"quietEnabled"`
	QuietStart   string       `json:"quietStart"`
	QuietEnd     string       `json:"quietEnd"`
	Timezone     string       `json:"timezone"`
}

// DeliveryItem 投递审计列表项
type DeliveryItem struct {
	Delivery
	Title        string `json:"title"`
	Category     string `json:"category"`
	TemplateCode string `json:"templateCode"`
	ReceiverName string `json:"receiverName"`
}

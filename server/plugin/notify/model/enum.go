package model

// Category 消息分类，用于用户偏好开关粒度与收件箱分组
const (
	CategorySystem   = "system"   // 系统通知
	CategoryTodo     = "todo"     // 待办
	CategoryAnnounce = "announce" // 公告
	CategoryAlert    = "alert"    // 告警
	CategoryReport   = "report"   // 报表
)

// Channel 投递通道
const (
	ChannelInApp   = "inapp"
	ChannelEmail   = "email"
	ChannelWebhook = "webhook"
	ChannelSMS     = "sms"
)

// ReceiverType 接收人寻址方式
const (
	ReceiverUser    = "user"
	ReceiverEmail   = "email"
	ReceiverPhone   = "phone"
	ReceiverWebhook = "webhook"
)

// DeliveryStatus 投递状态
const (
	DeliveryQueued     = "queued"
	DeliveryRunning    = "running"
	DeliverySuccess    = "success"
	DeliveryFailed     = "failed"
	DeliverySuppressed = "suppressed"
)

// Priority 优先级，high 穿透免打扰
const (
	PriorityNormal = "normal"
	PriorityHigh   = "high"
)

// WebhookProvider webhook 通道内置的 IM 厂商
const (
	WebhookDingTalk = "dingtalk"
	WebhookWeCom    = "wecom"
	WebhookFeishu   = "feishu"
	WebhookGeneric  = "generic"
)

// SMSProvider 短信通道内置的云厂商
const (
	SMSAliyun  = "aliyun"
	SMSTencent = "tencent"
)

// SSE 事件名，前端 EventSource 按名订阅
const (
	EventMessage = "notify:message"
	EventRecall  = "notify:recall"
)

var (
	categories       = []string{CategorySystem, CategoryTodo, CategoryAnnounce, CategoryAlert, CategoryReport}
	channels         = []string{ChannelInApp, ChannelEmail, ChannelWebhook, ChannelSMS}
	webhookProviders = []string{WebhookDingTalk, WebhookWeCom, WebhookFeishu, WebhookGeneric}
	smsProviders     = []string{SMSAliyun, SMSTencent}
)

// Categories 返回全部消息分类
func Categories() []string { return append([]string(nil), categories...) }

// Channels 返回全部投递通道
func Channels() []string { return append([]string(nil), channels...) }

// WebhookProviders 返回内置的 webhook 厂商
func WebhookProviders() []string { return append([]string(nil), webhookProviders...) }

// SMSProviders 返回内置的短信厂商
func SMSProviders() []string { return append([]string(nil), smsProviders...) }

// IsValidCategory 分类是否受支持
func IsValidCategory(value string) bool { return contains(categories, value) }

// IsValidChannel 通道是否受支持
func IsValidChannel(value string) bool { return contains(channels, value) }

// IsValidWebhookProvider webhook 厂商是否受支持
func IsValidWebhookProvider(value string) bool { return contains(webhookProviders, value) }

// IsValidSMSProvider 短信厂商是否受支持
func IsValidSMSProvider(value string) bool { return contains(smsProviders, value) }

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

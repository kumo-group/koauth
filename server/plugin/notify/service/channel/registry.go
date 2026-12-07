package channel

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Policy 由 Service 层从运行配置填充，通道实现只消费不解析。
type Policy struct {
	Timeout            time.Duration
	HostWhitelist      []string
	DenyPrivateNetwork bool
}

// Settings 通道配置的明文视图。密钥由 Service 层解密后传入，通道实现不接触密文。
type Settings struct {
	Code            string
	Type            string
	Provider        string
	Endpoint        string
	Secret          string
	AccessKeyID     string
	AccessKeySecret string
	SignName        string
	TemplateID      string
	Region          string
	SDKAppID        string
	Policy          Policy
}

// Target 一次投递的接收人
type Target struct {
	Type   string
	UserID uint
	Addr   string
}

// Content 渲染完成的消息内容
type Content struct {
	MessageID  uint
	DeliveryID uint
	Category   string
	Title      string
	Body       string
	Link       string
	Payload    map[string]any
}

// Sender 一个投递通道的实现。新增通道只需实现该接口并在 init 中注册。
type Sender interface {
	Code() string
	Validate(target Target, settings Settings) error
	Send(ctx context.Context, target Target, settings Settings, content Content) error
}

var (
	registryMu sync.RWMutex
	registry   = map[string]Sender{}
)

// Register 注册一个通道实现，重复注册以最后一次为准。
func Register(sender Sender) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[sender.Code()] = sender
}

// Get 按通道编码取实现
func Get(code string) (Sender, error) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	sender, ok := registry[code]
	if !ok {
		return nil, fmt.Errorf("通道[%s]没有可用实现", code)
	}
	return sender, nil
}

// Registered 返回已注册的通道编码，按字典序排列便于展示
func Registered() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	codes := make([]string, 0, len(registry))
	for code := range registry {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

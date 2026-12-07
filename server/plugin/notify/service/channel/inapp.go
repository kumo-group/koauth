package channel

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kumo-group/koauth/pkg/sse"
)

// EventMessage 与 model.EventMessage 保持一致；channel 包不反向依赖 model，避免循环。
const EventMessage = "notify:message"

// InApp 站内信通道。投递记录本身就是收件箱条目，这里只负责给在线用户做实时加速推送。
// 用户不在线时静默丢弃：消息已落库，上线后靠收件箱接口补齐。
type InApp struct{}

func init() { Register(new(InApp)) }

func (c *InApp) Code() string { return "inapp" }

func (c *InApp) Validate(target Target, _ Settings) error {
	if target.UserID == 0 {
		return errors.New("站内信接收人必须是系统用户")
	}
	return nil
}

func (c *InApp) Send(_ context.Context, target Target, _ Settings, content Content) error {
	payload, err := json.Marshal(map[string]any{
		"ID":        content.DeliveryID,
		"messageID": content.MessageID,
		"category":  content.Category,
		"title":     content.Title,
		"body":      content.Body,
		"link":      content.Link,
	})
	if err != nil {
		return err
	}
	sse.Default().Publish(target.UserID, sse.Event{Name: EventMessage, Data: string(payload)})
	return nil
}

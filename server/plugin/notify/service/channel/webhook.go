package channel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Webhook 通道，内置钉钉、企业微信、飞书三家的签名与消息体。
// 调用方只提供标题正文，不需要关心各家协议差异。
type Webhook struct{}

func init() { Register(new(Webhook)) }

func (c *Webhook) Code() string { return "webhook" }

func (c *Webhook) Validate(target Target, settings Settings) error {
	endpoint := strings.TrimSpace(target.Addr)
	if endpoint == "" {
		endpoint = strings.TrimSpace(settings.Endpoint)
	}
	if endpoint == "" {
		return errors.New("webhook 地址为空")
	}
	provider := normalizeProvider(settings.Provider)
	switch provider {
	case "dingtalk", "wecom", "feishu", "generic":
	default:
		return fmt.Errorf("不支持的 webhook 厂商[%s]", settings.Provider)
	}
	return guardOutboundURL(endpoint, settings.Policy)
}

func (c *Webhook) Send(ctx context.Context, target Target, settings Settings, content Content) error {
	endpoint := strings.TrimSpace(target.Addr)
	if endpoint == "" {
		endpoint = strings.TrimSpace(settings.Endpoint)
	}
	provider := normalizeProvider(settings.Provider)
	secret := strings.TrimSpace(settings.Secret)
	timestamp := time.Now()

	var (
		body []byte
		err  error
	)
	switch provider {
	case "dingtalk":
		endpoint, err = signDingTalkURL(endpoint, secret, timestamp)
		if err != nil {
			return err
		}
		body, err = json.Marshal(dingTalkPayload(content))
	case "wecom":
		body, err = json.Marshal(weComPayload(content))
	case "feishu":
		body, err = json.Marshal(feishuPayload(content, secret, timestamp))
	default:
		body, err = json.Marshal(genericPayload(content))
	}
	if err != nil {
		return err
	}

	payload, err := postJSON(ctx, endpoint, nil, body, settings.Policy)
	if err != nil {
		return err
	}
	return checkWebhookResult(provider, payload)
}

func normalizeProvider(provider string) string {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		return "generic"
	}
	return provider
}

// signDingTalkURL 钉钉加签：HmacSHA256(timestamp + "\n" + secret, secret) → base64 → urlencode
func signDingTalkURL(endpoint, secret string, at time.Time) (string, error) {
	if secret == "" {
		return endpoint, nil
	}
	timestamp := strconv.FormatInt(at.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "\n" + secret))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("钉钉 webhook 地址解析失败: %w", err)
	}
	query := parsed.Query()
	query.Set("timestamp", timestamp)
	query.Set("sign", signature)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// feishuSign 飞书加签：以 timestamp + "\n" + secret 作为 HMAC 密钥对空串取签名
func feishuSign(secret string, at time.Time) (string, string) {
	if secret == "" {
		return "", ""
	}
	timestamp := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(timestamp+"\n"+secret))
	return timestamp, base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func dingTalkPayload(content Content) map[string]any {
	return map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]string{"title": content.Title, "text": markdownBody(content)},
	}
}

func weComPayload(content Content) map[string]any {
	return map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]string{"content": markdownBody(content)},
	}
}

func feishuPayload(content Content, secret string, at time.Time) map[string]any {
	payload := map[string]any{
		"msg_type": "text",
		"content":  map[string]string{"text": content.Title + "\n" + plainBody(content)},
	}
	if timestamp, signature := feishuSign(secret, at); signature != "" {
		payload["timestamp"] = timestamp
		payload["sign"] = signature
	}
	return payload
}

func genericPayload(content Content) map[string]any {
	return map[string]any{
		"messageID": content.MessageID,
		"category":  content.Category,
		"title":     content.Title,
		"body":      plainBody(content),
		"link":      content.Link,
		"payload":   content.Payload,
	}
}

func markdownBody(content Content) string {
	var builder strings.Builder
	builder.WriteString("## " + content.Title + "\n")
	if body := plainBody(content); body != "" {
		builder.WriteString(body + "\n")
	}
	if content.Link != "" {
		builder.WriteString("[查看详情](" + content.Link + ")")
	}
	return builder.String()
}

func plainBody(content Content) string {
	return strings.TrimSpace(stripHTML(content.Body))
}

// checkWebhookResult 三家 IM 都用 HTTP 200 承载业务失败，必须解析响应体才知道是否真的发出去了
func checkWebhookResult(provider string, payload []byte) error {
	if len(payload) == 0 {
		return nil
	}
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil // 非 JSON 响应，按 HTTP 状态码判定即可
	}
	switch provider {
	case "dingtalk", "wecom":
		if result.ErrCode != 0 {
			return fmt.Errorf("%s 返回错误 %d: %s", provider, result.ErrCode, result.ErrMsg)
		}
	case "feishu":
		if result.Code != 0 {
			return fmt.Errorf("飞书返回错误 %d: %s", result.Code, result.Msg)
		}
		if result.ErrCode != 0 {
			return fmt.Errorf("飞书返回错误 %d: %s", result.ErrCode, result.ErrMsg)
		}
	}
	return nil
}

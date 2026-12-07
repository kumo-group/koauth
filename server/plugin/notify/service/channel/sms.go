package channel

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SMS 短信通道，内置阿里云与腾讯云两家。两家都用各自的签名算法直连 HTTP 接口，
// 不引入厂商 SDK 依赖。
type SMS struct{}

func init() { Register(new(SMS)) }

func (c *SMS) Code() string { return "sms" }

var phonePattern = regexp.MustCompile(`^\+?[0-9]{6,20}$`)

func (c *SMS) Validate(target Target, settings Settings) error {
	phone := strings.TrimSpace(target.Addr)
	if phone == "" {
		return errors.New("短信接收人手机号为空")
	}
	if !phonePattern.MatchString(phone) {
		return fmt.Errorf("手机号[%s]格式非法", phone)
	}
	switch normalizeProvider(settings.Provider) {
	case "aliyun", "tencent":
	default:
		return fmt.Errorf("不支持的短信厂商[%s]", settings.Provider)
	}
	if settings.AccessKeyID == "" || settings.AccessKeySecret == "" {
		return errors.New("短信通道缺少访问密钥")
	}
	if settings.SignName == "" || settings.TemplateID == "" {
		return errors.New("短信通道缺少签名或模板ID")
	}
	return nil
}

func (c *SMS) Send(ctx context.Context, target Target, settings Settings, content Content) error {
	switch normalizeProvider(settings.Provider) {
	case "aliyun":
		return sendAliyunSMS(ctx, target, settings, content)
	case "tencent":
		return sendTencentSMS(ctx, target, settings, content)
	default:
		return fmt.Errorf("不支持的短信厂商[%s]", settings.Provider)
	}
}

// smsTemplateParams 短信模板变量取自消息 payload；payload 为空时退化为把标题塞进 content 变量。
func smsTemplateParams(content Content) map[string]string {
	params := map[string]string{}
	for key, value := range content.Payload {
		switch typed := value.(type) {
		case string:
			params[key] = typed
		case nil:
		default:
			params[key] = fmt.Sprintf("%v", typed)
		}
	}
	if len(params) == 0 {
		params["content"] = truncate(plainBody(content), 60)
	}
	return params
}

func smsTemplateValues(content Content) []string {
	params := smsTemplateParams(content)
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	values := make([]string, 0, len(keys))
	for _, key := range keys {
		values = append(values, params[key])
	}
	return values
}

// ---- 阿里云 ----

const aliyunSMSEndpoint = "https://dysmsapi.aliyuncs.com/"

func sendAliyunSMS(ctx context.Context, target Target, settings Settings, content Content) error {
	paramJSON, err := json.Marshal(smsTemplateParams(content))
	if err != nil {
		return err
	}
	region := settings.Region
	if region == "" {
		region = "cn-hangzhou"
	}
	params := map[string]string{
		"AccessKeyId":      settings.AccessKeyID,
		"Action":           "SendSms",
		"Format":           "JSON",
		"RegionId":         region,
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureNonce":   strconv.FormatInt(time.Now().UnixNano(), 10),
		"SignatureVersion": "1.0",
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"Version":          "2017-05-25",
		"PhoneNumbers":     strings.TrimSpace(target.Addr),
		"SignName":         settings.SignName,
		"TemplateCode":     settings.TemplateID,
		"TemplateParam":    string(paramJSON),
	}
	params["Signature"] = aliyunSignature("POST", params, settings.AccessKeySecret)

	endpoint := settings.Endpoint
	if strings.TrimSpace(endpoint) == "" {
		endpoint = aliyunSMSEndpoint
	}
	requestURL := endpoint + "?" + aliyunEncodeQuery(params)

	payload, err := postBody(ctx, requestURL, nil, "application/x-www-form-urlencoded", nil, settings.Policy)
	if err != nil {
		return err
	}
	var result struct {
		Code      string `json:"Code"`
		Message   string `json:"Message"`
		RequestId string `json:"RequestId"`
	}
	if err = json.Unmarshal(payload, &result); err != nil {
		return fmt.Errorf("阿里云短信响应解析失败: %w", err)
	}
	if !strings.EqualFold(result.Code, "OK") {
		return fmt.Errorf("阿里云短信发送失败 %s: %s", result.Code, result.Message)
	}
	return nil
}

// aliyunSignature 阿里云 RPC 签名：规范化查询串后用 HMAC-SHA1 加签
func aliyunSignature(method string, params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		if key == "Signature" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var canonical strings.Builder
	for index, key := range keys {
		if index > 0 {
			canonical.WriteString("&")
		}
		canonical.WriteString(aliyunPercentEncode(key))
		canonical.WriteString("=")
		canonical.WriteString(aliyunPercentEncode(params[key]))
	}
	stringToSign := method + "&" + aliyunPercentEncode("/") + "&" + aliyunPercentEncode(canonical.String())
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// aliyunPercentEncode 阿里云要求的 RFC3986 编码：空格用 %20，且 * 与 ~ 有特殊处理
func aliyunPercentEncode(value string) string {
	encoded := url.QueryEscape(value)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}

func aliyunEncodeQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, aliyunPercentEncode(key)+"="+aliyunPercentEncode(params[key]))
	}
	return strings.Join(parts, "&")
}

// ---- 腾讯云 ----

const (
	tencentSMSHost    = "sms.tencentcloudapi.com"
	tencentSMSVersion = "2021-01-11"
	tencentSMSService = "sms"
)

func sendTencentSMS(ctx context.Context, target Target, settings Settings, content Content) error {
	phone := strings.TrimSpace(target.Addr)
	if !strings.HasPrefix(phone, "+") {
		phone = "+86" + phone
	}
	region := settings.Region
	if region == "" {
		region = "ap-guangzhou"
	}
	body, err := json.Marshal(map[string]any{
		"PhoneNumberSet":   []string{phone},
		"SmsSdkAppId":      settings.SDKAppID,
		"SignName":         settings.SignName,
		"TemplateId":       settings.TemplateID,
		"TemplateParamSet": smsTemplateValues(content),
	})
	if err != nil {
		return err
	}

	host := tencentSMSHost
	endpoint := "https://" + host
	if custom := strings.TrimSpace(settings.Endpoint); custom != "" {
		endpoint = custom
		if parsed, parseErr := url.Parse(custom); parseErr == nil && parsed.Host != "" {
			host = parsed.Host
		}
	}

	now := time.Now().UTC()
	headers := tencentSignHeaders(host, region, settings, body, now)

	payload, err := postBody(ctx, endpoint, headers, "application/json; charset=utf-8", body, settings.Policy)
	if err != nil {
		return err
	}
	var result struct {
		Response struct {
			Error *struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
			SendStatusSet []struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"SendStatusSet"`
		} `json:"Response"`
	}
	if err = json.Unmarshal(payload, &result); err != nil {
		return fmt.Errorf("腾讯云短信响应解析失败: %w", err)
	}
	if result.Response.Error != nil {
		return fmt.Errorf("腾讯云短信发送失败 %s: %s", result.Response.Error.Code, result.Response.Error.Message)
	}
	for _, status := range result.Response.SendStatusSet {
		if !strings.EqualFold(status.Code, "Ok") {
			return fmt.Errorf("腾讯云短信发送失败 %s: %s", status.Code, status.Message)
		}
	}
	return nil
}

// tencentSignHeaders 腾讯云 TC3-HMAC-SHA256 签名
func tencentSignHeaders(host, region string, settings Settings, body []byte, now time.Time) map[string]string {
	timestamp := strconv.FormatInt(now.Unix(), 10)
	date := now.Format("2006-01-02")
	contentType := "application/json; charset=utf-8"

	canonicalHeaders := "content-type:" + contentType + "\nhost:" + host + "\n"
	signedHeaders := "content-type;host"
	hashedPayload := sha256Hex(body)
	canonicalRequest := strings.Join([]string{
		"POST", "/", "", canonicalHeaders, signedHeaders, hashedPayload,
	}, "\n")

	credentialScope := date + "/" + tencentSMSService + "/tc3_request"
	stringToSign := strings.Join([]string{
		"TC3-HMAC-SHA256", timestamp, credentialScope, sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	secretDate := hmacSHA256([]byte("TC3"+settings.AccessKeySecret), date)
	secretService := hmacSHA256(secretDate, tencentSMSService)
	secretSigning := hmacSHA256(secretService, "tc3_request")
	signature := hex.EncodeToString(hmacSHA256(secretSigning, stringToSign))

	authorization := fmt.Sprintf(
		"TC3-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		settings.AccessKeyID, credentialScope, signedHeaders, signature,
	)
	return map[string]string{
		"Authorization":  authorization,
		"Host":           host,
		"X-TC-Action":    "SendSms",
		"X-TC-Version":   tencentSMSVersion,
		"X-TC-Timestamp": timestamp,
		"X-TC-Region":    region,
	}
}

func sha256Hex(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	return mac.Sum(nil)
}

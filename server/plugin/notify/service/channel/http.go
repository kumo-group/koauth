package channel

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 64 << 10

// sanitizeHeader 剥离换行，防止邮件头注入
func sanitizeHeader(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(strings.TrimSpace(value))
}

// encodeHeaderWord 对非 ASCII 主题做 RFC 2047 编码
func encodeHeaderWord(value string) string {
	return mime.QEncoding.Encode("UTF-8", value)
}

// guardOutboundURL 出网校验：白名单为空表示禁止出网；开启内网拒绝时屏蔽回环、
// 私有网段、链路本地与云元数据地址，避免 webhook / 短信通道被当成 SSRF 跳板。
func guardOutboundURL(rawURL string, policy Policy) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("地址解析失败: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("只允许 http 或 https 地址")
	}
	host := parsed.Hostname()
	if host == "" {
		return errors.New("地址缺少主机名")
	}
	if len(policy.HostWhitelist) == 0 {
		return errors.New("未配置出网白名单，已拒绝该请求")
	}
	if !hostAllowed(host, policy.HostWhitelist) {
		return fmt.Errorf("主机[%s]不在出网白名单内", host)
	}
	if policy.DenyPrivateNetwork {
		if err = denyPrivateHost(host); err != nil {
			return err
		}
	}
	return nil
}

func hostAllowed(host string, whitelist []string) bool {
	host = strings.ToLower(host)
	for _, item := range whitelist {
		allowed := strings.ToLower(strings.TrimSpace(item))
		if allowed == "" {
			continue
		}
		if allowed == "*" || allowed == host {
			return true
		}
		if strings.HasPrefix(allowed, "*.") && strings.HasSuffix(host, allowed[1:]) {
			return true
		}
	}
	return false
}

func denyPrivateHost(host string) error {
	addrs := []net.IP{}
	if ip := net.ParseIP(host); ip != nil {
		addrs = append(addrs, ip)
	} else {
		resolved, err := net.LookupIP(host)
		if err != nil {
			return fmt.Errorf("主机名解析失败: %w", err)
		}
		addrs = append(addrs, resolved...)
	}
	for _, ip := range addrs {
		if isPrivateIP(ip) {
			return fmt.Errorf("主机[%s]解析到内网地址，已拒绝", host)
		}
	}
	return nil
}

func isPrivateIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	// 云厂商实例元数据地址
	return ip.Equal(net.ParseIP("169.254.169.254"))
}

// postJSON 统一的出网 POST：先做出网校验，再带超时发起请求，
// 并拒绝跨主机重定向，响应体读取上限 64KB。
func postJSON(ctx context.Context, rawURL string, headers map[string]string, body []byte, policy Policy) ([]byte, error) {
	return postBody(ctx, rawURL, headers, "application/json; charset=utf-8", body, policy)
}

// postBody 与 postJSON 相同，但允许指定 Content-Type，供短信等非 JSON 协议使用。
func postBody(ctx context.Context, rawURL string, headers map[string]string, contentType string, body []byte, policy Policy) ([]byte, error) {
	if err := guardOutboundURL(rawURL, policy); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrOutboundBlocked, err.Error())
	}
	timeout := policy.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, http.MethodPost, rawURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 0 && req.URL.Host != via[0].URL.Host {
				return errors.New("拒绝跨主机重定向")
			}
			if len(via) >= 3 {
				return errors.New("重定向次数过多")
			}
			return nil
		},
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return payload, fmt.Errorf("对端返回 HTTP %d: %s", response.StatusCode, truncate(string(payload), 300))
	}
	return payload, nil
}

// ErrOutboundBlocked 出网被策略拦截，属于不可重试错误
var ErrOutboundBlocked = errors.New("出网请求被策略拦截")

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}

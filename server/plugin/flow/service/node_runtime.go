package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
)

type httpNodeConfig struct {
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	Headers    map[string]string      `json:"headers"`
	Query      map[string]string      `json:"query"`
	BodyType   string                 `json:"bodyType"`
	Body       interface{}            `json:"body"`
	TimeoutMS  int                    `json:"timeoutMs"`
	ResultPath string                 `json:"resultPath"`
	ResultKey  string                 `json:"resultKey"`
	Extra      map[string]interface{} `json:"-"`
}

type scriptNodeConfig struct {
	Runner     string                 `json:"runner"`
	Script     string                 `json:"script"`
	TimeoutMS  int                    `json:"timeoutMs"`
	OutputType string                 `json:"outputType"`
	ResultPath string                 `json:"resultPath"`
	ResultKey  string                 `json:"resultKey"`
	Env        map[string]string      `json:"env"`
	WorkDir    string                 `json:"workDir"`
	Extra      map[string]interface{} `json:"-"`
}

type flowIPResolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

type flowContextDialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

var templateRegexp = regexp.MustCompile(`\{\{\s*([^{}]+?)\s*\}\}`)

const maxNodeOutputBytes = 64 << 10

func parseHTTPNodeConfig(raw datatypes.JSON) (httpNodeConfig, error) {
	cfg := httpNodeConfig{
		Method:    http.MethodGet,
		BodyType:  "json",
		TimeoutMS: 15000,
		ResultKey: "httpResult",
		Headers:   map[string]string{},
		Query:     map[string]string{},
	}
	if len(raw) == 0 {
		return cfg, errors.New("HTTP节点缺少配置")
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return cfg, fmt.Errorf("HTTP节点配置格式错误: %w", err)
	}
	cfg.Extra = payload

	if method, ok := payload["method"]; ok {
		cfg.Method = strings.ToUpper(strings.TrimSpace(fmt.Sprint(method)))
	}
	if cfg.Method == "" {
		cfg.Method = http.MethodGet
	}
	if u, ok := payload["url"]; ok {
		cfg.URL = strings.TrimSpace(fmt.Sprint(u))
	}
	if cfg.URL == "" {
		return cfg, errors.New("HTTP节点配置缺少url")
	}
	if timeoutMS, ok := anyToInt(payload["timeoutMs"]); ok && timeoutMS > 0 {
		cfg.TimeoutMS = timeoutMS
	}
	if resultPath, ok := payload["resultPath"]; ok {
		cfg.ResultPath = strings.TrimSpace(fmt.Sprint(resultPath))
	}
	if resultKey, ok := payload["resultKey"]; ok {
		k := strings.TrimSpace(fmt.Sprint(resultKey))
		if k != "" {
			cfg.ResultKey = k
		}
	}
	if bodyType, ok := payload["bodyType"]; ok {
		cfg.BodyType = strings.ToLower(strings.TrimSpace(fmt.Sprint(bodyType)))
	}
	if cfg.BodyType == "" {
		cfg.BodyType = "json"
	}
	cfg.Headers = normalizeStringMap(payload["headers"])
	cfg.Query = normalizeStringMap(payload["query"])
	if body, ok := payload["body"]; ok {
		cfg.Body = body
	}

	return cfg, nil
}

func parseScriptNodeConfig(raw datatypes.JSON) (scriptNodeConfig, error) {
	cfg := scriptNodeConfig{
		Runner:     "auto",
		TimeoutMS:  15000,
		OutputType: "auto",
		ResultKey:  "scriptResult",
		Env:        map[string]string{},
	}
	if len(raw) == 0 {
		return cfg, errors.New("脚本节点缺少配置")
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return cfg, fmt.Errorf("脚本节点配置格式错误: %w", err)
	}
	cfg.Extra = payload

	if runner, ok := payload["runner"]; ok {
		cfg.Runner = strings.TrimSpace(fmt.Sprint(runner))
	}
	if cfg.Runner == "" {
		cfg.Runner = "auto"
	}
	if script, ok := payload["script"]; ok {
		cfg.Script = fmt.Sprint(script)
	}
	if strings.TrimSpace(cfg.Script) == "" {
		return cfg, errors.New("脚本节点配置缺少script")
	}
	if timeoutMS, ok := anyToInt(payload["timeoutMs"]); ok && timeoutMS > 0 {
		cfg.TimeoutMS = timeoutMS
	}
	if outputType, ok := payload["outputType"]; ok {
		cfg.OutputType = strings.ToLower(strings.TrimSpace(fmt.Sprint(outputType)))
	}
	if cfg.OutputType == "" {
		cfg.OutputType = "auto"
	}
	if resultPath, ok := payload["resultPath"]; ok {
		cfg.ResultPath = strings.TrimSpace(fmt.Sprint(resultPath))
	}
	if resultKey, ok := payload["resultKey"]; ok {
		k := strings.TrimSpace(fmt.Sprint(resultKey))
		if k != "" {
			cfg.ResultKey = k
		}
	}
	if workDir, ok := payload["workDir"]; ok {
		cfg.WorkDir = strings.TrimSpace(fmt.Sprint(workDir))
	}
	cfg.Env = normalizeStringMap(payload["env"])

	return cfg, nil
}

func (flowService *FlowService) executeHTTPNode(node model.Node, attr datatypes.JSON) (nextAttr datatypes.JSON, stepAttr datatypes.JSON, err error) {
	cfg, err := parseHTTPNodeConfig(node.Data.HTTPConfig)
	if err != nil {
		return nil, nil, err
	}

	attrMap := jsonToMap(attr)
	realURL := renderTemplateString(cfg.URL, attrMap)
	parsedURL, err := url.Parse(realURL)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP节点URL[%s]不合法: %w", realURL, err)
	}
	runtimeConfig := RuntimeFlowConfig()
	if err = guardFlowHTTPURL(parsedURL, runtimeConfig); err != nil {
		return nil, nil, err
	}

	resolvedQuery := map[string]string{}
	queryValues := parsedURL.Query()
	for key, value := range cfg.Query {
		resolved := renderTemplateString(value, attrMap)
		resolvedQuery[key] = resolved
		queryValues.Set(key, resolved)
	}
	parsedURL.RawQuery = queryValues.Encode()

	resolvedHeaders := map[string]string{}
	for key, value := range cfg.Headers {
		resolvedHeaders[key] = renderTemplateString(value, attrMap)
	}

	var requestBody interface{}
	var bodyReader io.Reader
	switch strings.ToLower(cfg.BodyType) {
	case "none":
		// no body
	case "text":
		textBody := renderTemplateString(fmt.Sprint(cfg.Body), attrMap)
		requestBody = textBody
		bodyReader = strings.NewReader(textBody)
	default:
		if cfg.Body != nil {
			jsonBody := renderTemplateValue(cfg.Body, attrMap)
			requestBody = jsonBody
			bodyBytes, marshalErr := json.Marshal(jsonBody)
			if marshalErr != nil {
				return nil, nil, fmt.Errorf("HTTP节点Body序列化失败: %w", marshalErr)
			}
			bodyReader = bytes.NewReader(bodyBytes)
		}
	}

	timeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
	maxTimeout := time.Duration(runtimeConfig.HTTPNodeTimeout) * time.Second
	if timeout <= 0 || timeout > maxTimeout {
		timeout = maxTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, cfg.Method, parsedURL.String(), bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP请求构建失败: %w", err)
	}
	for key, value := range resolvedHeaders {
		req.Header.Set(key, value)
	}
	if strings.ToLower(cfg.BodyType) != "text" && strings.ToLower(cfg.BodyType) != "none" && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{
		Timeout:   timeout,
		Transport: newFlowHTTPTransport(runtimeConfig, timeout),
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("HTTP节点重定向次数过多")
			}
			if len(via) > 0 && !strings.EqualFold(next.URL.Host, via[0].URL.Host) {
				return errors.New("HTTP节点禁止跨 Host 重定向")
			}
			return guardFlowHTTPURL(next.URL, runtimeConfig)
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxNodeOutputBytes+1))
	if err != nil {
		return nil, nil, fmt.Errorf("HTTP响应读取失败: %w", err)
	}
	if len(respBytes) > maxNodeOutputBytes {
		return nil, nil, errors.New("HTTP节点响应超过 64KB 上限")
	}

	responseBody := parseJSONOrString(respBytes)
	responseHeaders := map[string]string{}
	for key, values := range resp.Header {
		responseHeaders[key] = strings.Join(values, ",")
	}

	responsePayload := map[string]interface{}{
		"statusCode": resp.StatusCode,
		"status":     resp.Status,
		"headers":    responseHeaders,
		"body":       responseBody,
		"rawBody":    string(respBytes),
	}

	resultValue := responseBody
	if strings.TrimSpace(cfg.ResultPath) != "" {
		if v, ok := getValueByPathAny(responsePayload, cfg.ResultPath); ok {
			resultValue = v
		} else if v, ok := getValueByPathAny(responseBody, cfg.ResultPath); ok {
			resultValue = v
		} else {
			resultValue = nil
		}
	}

	nextMap := cloneStringAnyMap(attrMap)
	nextMap["http"] = responsePayload
	nextMap[cfg.ResultKey] = resultValue

	stepMap := map[string]interface{}{
		"request": map[string]interface{}{
			"method":  cfg.Method,
			"url":     parsedURL.String(),
			"headers": resolvedHeaders,
			"query":   resolvedQuery,
			"body":    requestBody,
		},
		"response":  responsePayload,
		"resultKey": cfg.ResultKey,
		"result":    resultValue,
	}

	return mustJSON(nextMap), mustJSON(stepMap), nil
}

func (flowService *FlowService) executeScriptNode(node model.Node, attr datatypes.JSON) (nextAttr datatypes.JSON, stepAttr datatypes.JSON, err error) {
	runtimeConfig := RuntimeFlowConfig()
	if !runtimeConfig.ScriptNodeEnabled {
		return nil, nil, errors.New("脚本节点未启用")
	}
	cfg, err := parseScriptNodeConfig(node.Data.ScriptConfig)
	if err != nil {
		return nil, nil, err
	}

	attrMap := jsonToMap(attr)
	scriptContent := renderTemplateString(cfg.Script, attrMap)
	if strings.TrimSpace(scriptContent) == "" {
		return nil, nil, errors.New("脚本内容为空")
	}

	runner, err := allowedScriptRunner(cfg.Runner, runtimeConfig.ScriptRunnerWhitelist)
	if err != nil {
		return nil, nil, err
	}
	timeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
	maxTimeout := time.Duration(runtimeConfig.ScriptTimeout) * time.Second
	if timeout <= 0 || timeout > maxTimeout {
		timeout = maxTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	commandName, commandArgs, err := buildScriptCommand(runner, scriptContent)
	if err != nil {
		return nil, nil, err
	}

	cmd := exec.CommandContext(ctx, commandName, commandArgs...)
	cmd.Stdin = strings.NewReader(scriptContent)
	if strings.TrimSpace(cfg.WorkDir) != "" {
		cmd.Dir = cfg.WorkDir
	}
	cmd.Env = append(os.Environ(), fmt.Sprintf("FLOW_INPUT_JSON=%s", normalizeJSON(attr, "{}")))
	for key, value := range cfg.Env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, renderTemplateString(value, attrMap)))
	}

	stdoutBuffer := &limitedBuffer{limit: maxNodeOutputBytes}
	stderrBuffer := &limitedBuffer{limit: maxNodeOutputBytes}
	cmd.Stdout = stdoutBuffer
	cmd.Stderr = stderrBuffer

	runErr := cmd.Run()
	stdoutText := strings.TrimSpace(stdoutBuffer.String())
	stderrText := strings.TrimSpace(stderrBuffer.String())
	if stdoutBuffer.exceeded || stderrBuffer.exceeded {
		return nil, nil, errors.New("脚本节点输出超过 64KB 上限")
	}
	exitCode := 0
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
		return nil, nil, fmt.Errorf("脚本执行失败(exit=%d): %s", exitCode, stderrText)
	}

	outputValue, parseErr := parseScriptOutput(cfg.OutputType, stdoutText)
	if parseErr != nil {
		return nil, nil, parseErr
	}

	resultValue := outputValue
	if strings.TrimSpace(cfg.ResultPath) != "" {
		if v, ok := getValueByPathAny(outputValue, cfg.ResultPath); ok {
			resultValue = v
		} else {
			resultValue = nil
		}
	}

	scriptPayload := map[string]interface{}{
		"runner":   runner,
		"stdout":   stdoutText,
		"stderr":   stderrText,
		"exitCode": exitCode,
		"output":   outputValue,
	}

	nextMap := cloneStringAnyMap(attrMap)
	nextMap["script"] = scriptPayload
	nextMap[cfg.ResultKey] = resultValue

	stepMap := map[string]interface{}{
		"script":    scriptContent,
		"runner":    runner,
		"stdout":    stdoutText,
		"stderr":    stderrText,
		"resultKey": cfg.ResultKey,
		"result":    resultValue,
		"output":    outputValue,
	}

	return mustJSON(nextMap), mustJSON(stepMap), nil
}

func buildScriptCommand(runner string, scriptContent string) (string, []string, error) {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(runner)))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	switch base {
	case "powershell", "pwsh":
		return runner, []string{"-NoProfile", "-NonInteractive", "-Command", "-"}, nil
	case "bash", "sh":
		return runner, []string{"-s"}, nil
	case "python", "python3", "node":
		return runner, []string{"-"}, nil
	default:
		return "", nil, fmt.Errorf("不支持通过 stdin 执行的脚本解释器[%s]", runner)
	}
}

func allowedScriptRunner(runner string, rawWhitelist datatypes.JSON) (string, error) {
	runner = strings.TrimSpace(runner)
	if runner == "" || !filepath.IsAbs(runner) {
		return "", errors.New("脚本 runner 必须是绝对路径")
	}
	var whitelist []string
	if err := json.Unmarshal(rawWhitelist, &whitelist); err != nil {
		return "", errors.New("脚本 runner 白名单格式错误")
	}
	cleanRunner := filepath.Clean(runner)
	for _, allowed := range whitelist {
		cleanAllowed := filepath.Clean(strings.TrimSpace(allowed))
		if filepath.IsAbs(cleanAllowed) && strings.EqualFold(cleanAllowed, cleanRunner) {
			return cleanRunner, nil
		}
	}
	return "", fmt.Errorf("脚本 runner[%s]不在白名单内", runner)
}

func guardFlowHTTPURL(parsed *url.URL, config model.FlowConfig) error {
	if parsed == nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("HTTP节点只允许 http 或 https 地址")
	}
	host := parsed.Hostname()
	if host == "" {
		return errors.New("HTTP节点地址缺少主机名")
	}
	_, err := resolveFlowHTTPAddresses(context.Background(), host, config, net.DefaultResolver)
	return err
}

func resolveFlowHTTPAddresses(ctx context.Context, host string, config model.FlowConfig, resolver flowIPResolver) ([]net.IPAddr, error) {
	var whitelist []string
	if err := json.Unmarshal(config.HTTPHostWhitelist, &whitelist); err != nil || len(whitelist) == 0 {
		return nil, errors.New("HTTP节点未配置出网白名单")
	}
	if !flowHostAllowed(host, whitelist) {
		return nil, fmt.Errorf("HTTP节点主机[%s]不在出网白名单内", host)
	}
	if !config.HTTPDenyPrivateNetwork {
		return nil, nil
	}
	addresses := make([]net.IPAddr, 0, 2)
	if ip := net.ParseIP(host); ip != nil {
		addresses = append(addresses, net.IPAddr{IP: ip})
	} else {
		resolved, err := resolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, fmt.Errorf("HTTP节点主机解析失败: %w", err)
		}
		addresses = append(addresses, resolved...)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("HTTP节点主机[%s]未解析到地址", host)
	}
	for _, address := range addresses {
		if isDisallowedFlowHTTPIP(address.IP) {
			return nil, fmt.Errorf("HTTP节点主机[%s]解析到内网地址，已拒绝", host)
		}
	}
	return addresses, nil
}

func newFlowHTTPTransport(config model.FlowConfig, timeout time.Duration) *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialFlowHTTPContext(ctx, network, address, config, net.DefaultResolver, dialer)
	}
	return transport
}

func dialFlowHTTPContext(
	ctx context.Context,
	network string,
	address string,
	config model.FlowConfig,
	resolver flowIPResolver,
	dialer flowContextDialer,
) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("HTTP节点拨号地址不合法: %w", err)
	}
	addresses, err := resolveFlowHTTPAddresses(ctx, host, config, resolver)
	if err != nil {
		return nil, err
	}
	if !config.HTTPDenyPrivateNetwork {
		return dialer.DialContext(ctx, network, address)
	}
	var lastErr error
	for _, resolved := range addresses {
		dialHost := resolved.IP.String()
		if resolved.Zone != "" {
			dialHost += "%" + resolved.Zone
		}
		connection, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(dialHost, port))
		if dialErr == nil {
			return connection, nil
		}
		lastErr = dialErr
	}
	return nil, fmt.Errorf("HTTP节点连接已校验地址失败: %w", lastErr)
}

func flowHostAllowed(host string, whitelist []string) bool {
	host = strings.ToLower(host)
	for _, item := range whitelist {
		allowed := strings.ToLower(strings.TrimSpace(item))
		if allowed == host || (strings.HasPrefix(allowed, "*.") && strings.HasSuffix(host, allowed[1:])) {
			return true
		}
	}
	return false
}

func isDisallowedFlowHTTPIP(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1]&0xc0 == 0x40 {
		return true
	}
	return ip.Equal(net.ParseIP("169.254.169.254"))
}

type limitedBuffer struct {
	buffer   bytes.Buffer
	limit    int
	exceeded bool
}

func (w *limitedBuffer) Write(payload []byte) (int, error) {
	if w.buffer.Len()+len(payload) > w.limit {
		remaining := w.limit - w.buffer.Len()
		if remaining > 0 {
			_, _ = w.buffer.Write(payload[:remaining])
		}
		w.exceeded = true
		return len(payload), nil
	}
	return w.buffer.Write(payload)
}

func (w *limitedBuffer) String() string {
	return w.buffer.String()
}

func parseScriptOutput(outputType string, stdoutText string) (interface{}, error) {
	mode := strings.ToLower(strings.TrimSpace(outputType))
	if mode == "" {
		mode = "auto"
	}
	switch mode {
	case "text":
		return stdoutText, nil
	case "json":
		if strings.TrimSpace(stdoutText) == "" {
			return map[string]interface{}{}, nil
		}
		var parsed interface{}
		if err := json.Unmarshal([]byte(stdoutText), &parsed); err != nil {
			return nil, fmt.Errorf("脚本输出不是合法JSON: %w", err)
		}
		return parsed, nil
	default:
		if strings.TrimSpace(stdoutText) == "" {
			return "", nil
		}
		var parsed interface{}
		if err := json.Unmarshal([]byte(stdoutText), &parsed); err == nil {
			return parsed, nil
		}
		return stdoutText, nil
	}
}

func normalizeStringMap(raw interface{}) map[string]string {
	result := map[string]string{}
	switch value := raw.(type) {
	case map[string]interface{}:
		for key, v := range value {
			result[key] = fmt.Sprint(v)
		}
	case map[string]string:
		for key, v := range value {
			result[key] = v
		}
	}
	return result
}

func anyToInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case float32:
		return int(v), true
	case json.Number:
		i, err := v.Int64()
		if err != nil {
			return 0, false
		}
		return int(i), true
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, false
		}
		var i int
		_, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &i)
		if err != nil {
			return 0, false
		}
		return i, true
	default:
		return 0, false
	}
}

func jsonToMap(raw datatypes.JSON) map[string]interface{} {
	result := map[string]interface{}{}
	if len(raw) == 0 {
		return result
	}
	_ = json.Unmarshal(raw, &result)
	return result
}

func cloneStringAnyMap(source map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{}
	for key, value := range source {
		result[key] = value
	}
	return result
}

func parseJSONOrString(data []byte) interface{} {
	text := strings.TrimSpace(string(data))
	if text == "" {
		return ""
	}
	var parsed interface{}
	if err := json.Unmarshal([]byte(text), &parsed); err == nil {
		return parsed
	}
	return text
}

func renderTemplateString(tpl string, contextData map[string]interface{}) string {
	if strings.TrimSpace(tpl) == "" {
		return tpl
	}
	return templateRegexp.ReplaceAllStringFunc(tpl, func(match string) string {
		groups := templateRegexp.FindStringSubmatch(match)
		if len(groups) < 2 {
			return match
		}
		path := strings.TrimSpace(groups[1])
		if path == "" {
			return ""
		}
		value, ok := getValueByPathAny(contextData, path)
		if !ok || value == nil {
			return ""
		}
		switch v := value.(type) {
		case string:
			return v
		default:
			b, err := json.Marshal(v)
			if err != nil {
				return fmt.Sprint(v)
			}
			return string(b)
		}
	})
}

func renderTemplateValue(value interface{}, contextData map[string]interface{}) interface{} {
	switch v := value.(type) {
	case string:
		return renderTemplateString(v, contextData)
	case map[string]interface{}:
		result := map[string]interface{}{}
		for key, item := range v {
			result[key] = renderTemplateValue(item, contextData)
		}
		return result
	case []interface{}:
		result := make([]interface{}, 0, len(v))
		for _, item := range v {
			result = append(result, renderTemplateValue(item, contextData))
		}
		return result
	default:
		return v
	}
}

func getValueByPathAny(root interface{}, path string) (interface{}, bool) {
	trimmedPath := strings.TrimSpace(path)
	trimmedPath = strings.TrimPrefix(trimmedPath, "attr.")
	if trimmedPath == "" {
		return root, true
	}

	parts := strings.Split(trimmedPath, ".")
	current := root
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, false
		}
		switch node := current.(type) {
		case map[string]interface{}:
			next, ok := node[part]
			if !ok {
				return nil, false
			}
			current = next
		case []interface{}:
			index, ok := anyToInt(part)
			if !ok || index < 0 || index >= len(node) {
				return nil, false
			}
			current = node[index]
		default:
			return nil, false
		}
	}
	return current, true
}

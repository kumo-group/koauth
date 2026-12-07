package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	htmlTemplate "html/template"
	"strings"
	textTemplate "text/template"

	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/datatypes"
)

// rendered 一次渲染的产物
type rendered struct {
	Title string
	Body  string
}

// htmlChannels 需要 HTML 转义的通道。其余通道走纯文本模板，避免把转义实体带进短信。
var htmlChannels = map[string]bool{model.ChannelEmail: true}

// renderTemplate 按通道渲染模板。HTML 通道统一走 html/template 自动转义，
// 调用方不需要也不应该自己拼 EscapeString。
func renderTemplate(tpl model.Template, channelCode string, vars map[string]any) (rendered, error) {
	titleTpl, bodyTpl := tpl.TitleTpl, tpl.BodyTpl
	if override, ok := channelOverride(tpl, channelCode); ok {
		if strings.TrimSpace(override.TitleTpl) != "" {
			titleTpl = override.TitleTpl
		}
		if strings.TrimSpace(override.BodyTpl) != "" {
			bodyTpl = override.BodyTpl
		}
	}
	return renderPair(titleTpl, bodyTpl, channelCode, vars)
}

func renderPair(titleTpl, bodyTpl, channelCode string, vars map[string]any) (rendered, error) {
	// 标题始终按纯文本渲染：转义实体出现在邮件主题或站内信标题里只会是噪音
	title, err := renderText(titleTpl, vars)
	if err != nil {
		return rendered{}, fmt.Errorf("标题模板渲染失败: %w", err)
	}
	var body string
	if htmlChannels[channelCode] {
		body, err = renderHTML(bodyTpl, vars)
	} else {
		body, err = renderText(bodyTpl, vars)
	}
	if err != nil {
		return rendered{}, fmt.Errorf("正文模板渲染失败: %w", err)
	}
	return rendered{Title: strings.TrimSpace(title), Body: body}, nil
}

func renderText(tpl string, vars map[string]any) (string, error) {
	if strings.TrimSpace(tpl) == "" {
		return "", nil
	}
	parsed, err := textTemplate.New("notify").Option("missingkey=zero").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buffer bytes.Buffer
	if err = parsed.Execute(&buffer, vars); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func renderHTML(tpl string, vars map[string]any) (string, error) {
	if strings.TrimSpace(tpl) == "" {
		return "", nil
	}
	parsed, err := htmlTemplate.New("notify").Option("missingkey=zero").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buffer bytes.Buffer
	if err = parsed.Execute(&buffer, vars); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func channelOverride(tpl model.Template, channelCode string) (model.ChannelOverride, bool) {
	if len(tpl.ChannelOverrides) == 0 || channelCode == "" {
		return model.ChannelOverride{}, false
	}
	overrides := map[string]model.ChannelOverride{}
	if err := json.Unmarshal(tpl.ChannelOverrides, &overrides); err != nil {
		return model.ChannelOverride{}, false
	}
	override, ok := overrides[channelCode]
	return override, ok
}

// templateVars 解析模板的变量声明
func templateVars(tpl model.Template) []model.TemplateVar {
	if len(tpl.Vars) == 0 {
		return nil
	}
	var declared []model.TemplateVar
	if err := json.Unmarshal(tpl.Vars, &declared); err != nil {
		return nil
	}
	return declared
}

// validateVars 校验必填变量。缺失时明确报出缺了哪些，而不是渲染出空洞正文。
func validateVars(tpl model.Template, vars map[string]any) error {
	missing := make([]string, 0)
	for _, declared := range templateVars(tpl) {
		if !declared.Required {
			continue
		}
		value, ok := vars[declared.Name]
		if !ok || value == nil || value == "" {
			missing = append(missing, declared.Name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrMissingVars, strings.Join(missing, ", "))
	}
	return nil
}

// templateChannels 解析模板允许的通道，未声明时默认只走站内信
func templateChannels(tpl model.Template) []string {
	if len(tpl.Channels) == 0 {
		return []string{model.ChannelInApp}
	}
	var list []string
	if err := json.Unmarshal(tpl.Channels, &list); err != nil || len(list) == 0 {
		return []string{model.ChannelInApp}
	}
	result := make([]string, 0, len(list))
	for _, item := range list {
		item = strings.TrimSpace(item)
		if model.IsValidChannel(item) {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return []string{model.ChannelInApp}
	}
	return result
}

func varsFromJSON(raw datatypes.JSON) map[string]any {
	vars := map[string]any{}
	if len(raw) == 0 {
		return vars
	}
	if err := json.Unmarshal(raw, &vars); err != nil {
		return map[string]any{}
	}
	return vars
}

func varsToJSON(vars map[string]any) datatypes.JSON {
	if len(vars) == 0 {
		return datatypes.JSON([]byte("{}"))
	}
	raw, err := json.Marshal(vars)
	if err != nil {
		return datatypes.JSON([]byte("{}"))
	}
	return datatypes.JSON(raw)
}

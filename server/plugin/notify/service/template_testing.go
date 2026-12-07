package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	textTemplate "text/template"
	"text/template/parse"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/gorm"
)

// TestForm 根据所选通道解析实际会使用的模板文本，并生成动态参数表单定义。
func (s *templateService) TestForm(ctx context.Context, id uint, channelConfigCode string) (model.TemplateTestForm, error) {
	form := model.TemplateTestForm{}
	tpl, err := s.Get(ctx, id)
	if err != nil {
		return form, err
	}
	allowed := templateChannels(tpl)
	configs, err := templateTestChannelConfigs(ctx, allowed)
	if err != nil {
		return form, err
	}
	selected := model.ChannelConfig{}
	if strings.TrimSpace(channelConfigCode) != "" {
		selected, err = templateTestChannelConfig(ctx, allowed, channelConfigCode)
		if err != nil {
			return form, err
		}
	} else if len(configs) > 0 {
		selected = configs[0]
	}
	fields := make([]model.TemplateVar, 0)
	if selected.Code != "" {
		fields, err = templateTestVars(tpl, selected.Type)
		if err != nil {
			return form, err
		}
	}
	options := make([]model.TemplateTestChannel, 0, len(configs))
	for _, config := range configs {
		options = append(options, model.TemplateTestChannel{
			Code:     config.Code,
			Name:     config.Name,
			Type:     config.Type,
			Provider: config.Provider,
		})
	}
	return model.TemplateTestForm{
		ID:          tpl.ID,
		Name:        tpl.Name,
		ChannelCode: selected.Code,
		Channel:     selected.Type,
		Channels:    options,
		Vars:        fields,
	}, nil
}

// Test 将填写后的动态表单按指定通道交给正式投递链路。
// 测试消息允许使用停用模板，并跳过抑制窗口，避免连续测试被静默抑制。
func (s *templateService) Test(ctx context.Context, input model.TemplateTest, operatorID uint) (model.SendResult, error) {
	result := model.SendResult{}
	tpl, err := s.Get(ctx, input.ID)
	if err != nil {
		return result, err
	}
	config, err := templateTestChannelConfig(ctx, templateChannels(tpl), input.ChannelCode)
	if err != nil {
		return result, err
	}
	receiver, err := templateTestReceiver(config, input.Receiver, operatorID)
	if err != nil {
		return result, err
	}

	message := Message{
		BizKey:       fmt.Sprintf("notify:template-test:%d:%s", tpl.ID, uuid.NewString()),
		TemplateCode: tpl.Code,
		Receivers:    []ReceiverSpec{receiver},
		Vars:         varsFromJSON(input.Vars),
		BizType:      "notify_template_test",
		BizID:        strconv.FormatUint(uint64(tpl.ID), 10),
		SenderID:     operatorID,
		Channels:     []string{config.Type},
		channelCodes: map[string]string{config.Type: config.Code},
		skipSuppress: true,
	}
	return sendWithTemplateLoader(ctx, message, func(context.Context) (model.Template, error) {
		return tpl, nil
	})
}

func templateTestChannelConfigs(ctx context.Context, allowed []string) ([]model.ChannelConfig, error) {
	if len(allowed) == 0 {
		return []model.ChannelConfig{}, nil
	}
	var configs []model.ChannelConfig
	err := global.KMA_DB.WithContext(ctx).
		Where("enabled = ?", true).
		Where("type IN ?", allowed).
		Order("id ASC").
		Find(&configs).Error
	if err != nil {
		return nil, err
	}
	ranks := make(map[string]int, len(allowed))
	for index, channelType := range allowed {
		ranks[channelType] = index
	}
	sort.SliceStable(configs, func(i, j int) bool {
		leftRank := ranks[configs[i].Type]
		rightRank := ranks[configs[j].Type]
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		if configs[i].IsDefault != configs[j].IsDefault {
			return configs[i].IsDefault
		}
		return configs[i].ID < configs[j].ID
	})
	return configs, nil
}

func templateTestChannelConfig(ctx context.Context, allowed []string, code string) (model.ChannelConfig, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return model.ChannelConfig{}, fmt.Errorf("%w: 请选择已配置的通道", ErrChannelNotFound)
	}
	config, err := pickChannelConfig(ctx, "", code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return config, fmt.Errorf("%w: %s", ErrChannelNotFound, code)
		}
		return config, err
	}
	if !config.Enabled {
		return config, fmt.Errorf("%w: %s", ErrChannelDisabled, code)
	}
	for _, channelType := range allowed {
		if config.Type == channelType {
			return config, nil
		}
	}
	return config, fmt.Errorf("%w: %s", ErrInvalidChannel, config.Type)
}

func templateTestReceiver(config model.ChannelConfig, rawReceiver string, operatorID uint) (ReceiverSpec, error) {
	receiver := strings.TrimSpace(rawReceiver)
	switch config.Type {
	case model.ChannelInApp:
		userID := operatorID
		if receiver != "" {
			parsed, err := strconv.ParseUint(receiver, 10, 64)
			if err != nil || parsed == 0 {
				return ReceiverSpec{}, errors.New("站内信接收用户ID非法")
			}
			userID = uint(parsed)
		}
		if userID == 0 {
			return ReceiverSpec{}, ErrNoReceiver
		}
		return Users(userID), nil
	case model.ChannelEmail:
		if receiver == "" {
			return ReceiverSpec{}, errors.New("请填写收件邮箱")
		}
		return Emails(receiver), nil
	case model.ChannelSMS:
		if receiver == "" {
			return ReceiverSpec{}, errors.New("请填写接收手机号")
		}
		return Phones(receiver), nil
	case model.ChannelWebhook:
		receiver = strings.TrimSpace(config.Endpoint)
		if receiver == "" {
			return ReceiverSpec{}, errors.New("所选 Webhook 通道未配置地址")
		}
		return Webhooks(receiver), nil
	default:
		return ReceiverSpec{}, fmt.Errorf("%w: %s", ErrInvalidChannel, config.Type)
	}
}

func templateTestVars(tpl model.Template, channelCode string) ([]model.TemplateVar, error) {
	declared := templateVars(tpl)
	fields := make([]model.TemplateVar, 0, len(declared))
	seen := make(map[string]struct{}, len(declared))
	for _, field := range declared {
		field.Name = strings.TrimSpace(field.Name)
		if field.Name == "" {
			continue
		}
		if _, exists := seen[field.Name]; exists {
			continue
		}
		if strings.TrimSpace(field.Label) == "" {
			field.Label = field.Name
		}
		if strings.TrimSpace(field.Type) == "" {
			field.Type = "string"
		}
		fields = append(fields, field)
		seen[field.Name] = struct{}{}
	}

	titleTpl, bodyTpl := tpl.TitleTpl, tpl.BodyTpl
	if override, ok := channelOverride(tpl, channelCode); ok {
		if strings.TrimSpace(override.TitleTpl) != "" {
			titleTpl = override.TitleTpl
		}
		if strings.TrimSpace(override.BodyTpl) != "" {
			bodyTpl = override.BodyTpl
		}
	}
	referenced, err := referencedTemplateVars(titleTpl, bodyTpl)
	if err != nil {
		return nil, err
	}
	for _, name := range referenced {
		if _, exists := seen[name]; exists {
			continue
		}
		fields = append(fields, model.TemplateVar{Name: name, Label: name, Type: "string"})
		seen[name] = struct{}{}
	}
	return fields, nil
}

func referencedTemplateVars(sources ...string) ([]string, error) {
	names := make([]string, 0)
	seen := map[string]struct{}{}
	for index, source := range sources {
		if strings.TrimSpace(source) == "" {
			continue
		}
		parsed, err := textTemplate.New(fmt.Sprintf("notify-test-%d", index)).Parse(source)
		if err != nil {
			return nil, fmt.Errorf("模板参数识别失败: %w", err)
		}
		walkTemplateNode(parsed.Tree.Root, func(name string) {
			if name == "" {
				return
			}
			if _, exists := seen[name]; exists {
				return
			}
			seen[name] = struct{}{}
			names = append(names, name)
		})
	}
	return names, nil
}

func walkTemplateNode(node parse.Node, visit func(string)) {
	if node == nil {
		return
	}
	value := reflect.ValueOf(node)
	if value.Kind() == reflect.Ptr && value.IsNil() {
		return
	}
	switch current := node.(type) {
	case *parse.ListNode:
		for _, child := range current.Nodes {
			walkTemplateNode(child, visit)
		}
	case *parse.ActionNode:
		walkTemplateNode(current.Pipe, visit)
	case *parse.PipeNode:
		for _, command := range current.Cmds {
			walkTemplateNode(command, visit)
		}
	case *parse.CommandNode:
		for _, argument := range current.Args {
			walkTemplateNode(argument, visit)
		}
	case *parse.FieldNode:
		if len(current.Ident) > 0 {
			visit(current.Ident[0])
		}
	case *parse.ChainNode:
		walkTemplateNode(current.Node, visit)
		if _, isDot := current.Node.(*parse.DotNode); isDot && len(current.Field) > 0 {
			visit(current.Field[0])
		}
	case *parse.IfNode:
		walkTemplateBranch(current.BranchNode, visit)
	case *parse.RangeNode:
		walkTemplateBranch(current.BranchNode, visit)
	case *parse.WithNode:
		walkTemplateBranch(current.BranchNode, visit)
	case *parse.TemplateNode:
		walkTemplateNode(current.Pipe, visit)
	}
}

func walkTemplateBranch(branch parse.BranchNode, visit func(string)) {
	walkTemplateNode(branch.Pipe, visit)
	walkTemplateNode(branch.List, visit)
	walkTemplateNode(branch.ElseList, visit)
}

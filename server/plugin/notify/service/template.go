package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type templateService struct{}

// Create 新建模板
func (s *templateService) Create(ctx context.Context, input model.TemplateInput) (model.Template, error) {
	record := model.Template{}
	normalized, err := normalizeTemplateInput(input)
	if err != nil {
		return record, err
	}
	db := global.KMA_DB.WithContext(ctx)
	var count int64
	if err = db.Model(new(model.Template)).Where("code = ?", normalized.Code).Count(&count).Error; err != nil {
		return record, err
	}
	if count > 0 {
		return record, ErrTemplateCodeExists
	}
	record = normalized
	record.Version = 1
	err = db.Create(&record).Error
	return record, err
}

// Update 更新模板，用版本号做乐观锁，避免多人同时编辑互相静默覆盖
func (s *templateService) Update(ctx context.Context, input model.TemplateInput) (model.Template, error) {
	var record model.Template
	if input.ID == 0 {
		return record, errors.New("缺少模板ID")
	}
	normalized, err := normalizeTemplateInput(input)
	if err != nil {
		return record, err
	}
	db := global.KMA_DB.WithContext(ctx)
	if err = db.First(&record, input.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return record, ErrTemplateNotFound
		}
		return record, err
	}
	var count int64
	if err = db.Model(new(model.Template)).
		Where("code = ? AND id <> ?", normalized.Code, input.ID).Count(&count).Error; err != nil {
		return record, err
	}
	if count > 0 {
		return record, ErrTemplateCodeExists
	}

	updates := map[string]any{
		"code":              normalized.Code,
		"name":              normalized.Name,
		"category":          normalized.Category,
		"channels":          normalized.Channels,
		"title_tpl":         normalized.TitleTpl,
		"body_tpl":          normalized.BodyTpl,
		"channel_overrides": normalized.ChannelOverrides,
		"vars":              normalized.Vars,
		"description":       normalized.Description,
		"enabled":           normalized.Enabled,
		"version":           gorm.Expr("version + 1"),
	}
	query := db.Model(new(model.Template)).Where("id = ?", input.ID)
	if input.Version > 0 {
		query = query.Where("version = ?", input.Version)
	}
	result := query.Updates(updates)
	if result.Error != nil {
		return record, result.Error
	}
	if result.RowsAffected == 0 {
		return record, ErrTemplateConflict
	}
	err = db.First(&record, input.ID).Error
	return record, err
}

// Delete 删除模板
func (s *templateService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("缺少模板ID")
	}
	return global.KMA_DB.WithContext(ctx).Where("id = ?", id).Delete(new(model.Template)).Error
}

// Get 模板详情
func (s *templateService) Get(ctx context.Context, id uint) (model.Template, error) {
	var record model.Template
	err := global.KMA_DB.WithContext(ctx).First(&record, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return record, ErrTemplateNotFound
	}
	return record, err
}

// List 分页查询模板
func (s *templateService) List(ctx context.Context, search model.TemplateSearch) ([]model.Template, int64, error) {
	limit, offset := search.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(new(model.Template))
	if search.Category != "" {
		db = db.Where("category = ?", search.Category)
	}
	if search.Enabled != nil {
		db = db.Where("enabled = ?", *search.Enabled)
	}
	if search.Channel != "" {
		db = db.Where("channels LIKE ?", "%\""+search.Channel+"\"%")
	}
	if keyword := strings.TrimSpace(search.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("code LIKE ? OR name LIKE ?", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	var records []model.Template
	err := db.Order("id DESC").Find(&records).Error
	return records, total, err
}

// Preview 渲染预览。支持直接传模板文本预览未保存的草稿，也支持按 code 预览已存模板。
func (s *templateService) Preview(ctx context.Context, input model.TemplatePreview) (model.RenderedPreview, error) {
	preview := model.RenderedPreview{}
	channelCode := input.Channel
	if channelCode == "" {
		channelCode = model.ChannelInApp
	}
	vars := varsFromJSON(input.Vars)

	titleTpl, bodyTpl := input.TitleTpl, input.BodyTpl
	if strings.TrimSpace(titleTpl) == "" && strings.TrimSpace(input.Code) != "" {
		tpl, err := loadTemplateByCode(ctx, input.Code)
		if err != nil {
			return preview, err
		}
		if len(vars) == 0 {
			vars = exampleVars(tpl)
		}
		content, err := renderTemplate(tpl, channelCode, vars)
		if err != nil {
			return preview, err
		}
		return model.RenderedPreview{Title: content.Title, Body: content.Body}, nil
	}

	content, err := renderPair(titleTpl, bodyTpl, channelCode, vars)
	if err != nil {
		return preview, err
	}
	return model.RenderedPreview{Title: content.Title, Body: content.Body}, nil
}

// exampleVars 用模板变量声明里的示例值兜底，让预览不至于全是空洞
func exampleVars(tpl model.Template) map[string]any {
	vars := map[string]any{}
	for _, declared := range templateVars(tpl) {
		if declared.Example != "" {
			vars[declared.Name] = declared.Example
			continue
		}
		vars[declared.Name] = "{" + declared.Name + "}"
	}
	return vars
}

func normalizeTemplateInput(input model.TemplateInput) (model.Template, error) {
	record := model.Template{}
	code := strings.TrimSpace(input.Code)
	if code == "" {
		return record, errors.New("模板编码不能为空")
	}
	if !model.IsValidCategory(input.Category) {
		return record, fmt.Errorf("%w: %s", ErrInvalidCategory, input.Category)
	}
	if strings.TrimSpace(input.TitleTpl) == "" {
		return record, errors.New("标题模板不能为空")
	}

	allowed := make([]string, 0, len(input.Channels))
	for _, item := range input.Channels {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !model.IsValidChannel(item) {
			return record, fmt.Errorf("%w: %s", ErrInvalidChannel, item)
		}
		allowed = append(allowed, item)
	}
	if len(allowed) == 0 {
		allowed = []string{model.ChannelInApp}
	}
	channelsJSON, err := json.Marshal(allowed)
	if err != nil {
		return record, err
	}

	record = model.Template{
		Code:             code,
		Name:             strings.TrimSpace(input.Name),
		Category:         input.Category,
		Channels:         datatypes.JSON(channelsJSON),
		TitleTpl:         input.TitleTpl,
		BodyTpl:          input.BodyTpl,
		ChannelOverrides: normalizeJSONOr(input.ChannelOverrides, "{}"),
		Vars:             normalizeJSONOr(input.Vars, "[]"),
		Description:      strings.TrimSpace(input.Description),
		Enabled:          input.Enabled,
	}
	record.ID = input.ID

	// 立刻用示例变量试渲染一次，把模板语法错误挡在保存前而不是发送时
	if _, err = renderPair(record.TitleTpl, record.BodyTpl, model.ChannelInApp, exampleVars(record)); err != nil {
		return record, err
	}
	return record, nil
}

func normalizeJSONOr(raw datatypes.JSON, fallback string) datatypes.JSON {
	if len(raw) == 0 || !json.Valid(raw) {
		return datatypes.JSON([]byte(fallback))
	}
	return raw
}

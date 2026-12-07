package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/notify/service/channel"
	"gorm.io/gorm"
)

type channelService struct{}

// resolveChannelSettings 为一条投递解析通道配置：优先用投递上记录的通道编码，
// 否则取该类型的默认通道，再否则取任一启用通道。email 允许全部落空，
// 此时回落到系统邮件配置。
func resolveChannelSettings(ctx context.Context, entry model.Delivery) (channel.Settings, error) {
	runtime := RuntimeConfig()
	settings := channel.Settings{
		Type: entry.Channel,
		Policy: channel.Policy{
			Timeout:            time.Duration(runtime.DeliveryTimeout) * time.Second,
			HostWhitelist:      splitList(runtime.WebhookHostWhitelist),
			DenyPrivateNetwork: runtime.WebhookDenyPrivateNetwork,
		},
	}

	record, err := pickChannelConfig(ctx, entry.Channel, entry.ChannelCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if entry.Channel == model.ChannelEmail || entry.Channel == model.ChannelWebhook {
				return settings, nil // 邮件回落系统配置；webhook 地址已在投递记录上
			}
			return settings, fmt.Errorf("%w: %s", ErrChannelNotFound, entry.Channel)
		}
		return settings, err
	}
	if !record.Enabled {
		return settings, fmt.Errorf("%w: %s", ErrChannelDisabled, record.Code)
	}
	return channelSettingsFrom(record, settings.Policy)
}

func pickChannelConfig(ctx context.Context, channelType, code string) (model.ChannelConfig, error) {
	var record model.ChannelConfig
	query := global.KMA_DB.WithContext(ctx).Model(new(model.ChannelConfig))
	if strings.TrimSpace(code) != "" {
		query = query.Where("code = ?", code)
	} else {
		query = query.Where("type = ? AND enabled = ?", channelType, true).
			Order("is_default DESC, id ASC")
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return record, err
	}
	if count == 0 {
		return record, gorm.ErrRecordNotFound
	}
	result := query.Limit(1).Find(&record)
	if result.Error != nil {
		return record, result.Error
	}
	if result.RowsAffected == 0 {
		return record, gorm.ErrRecordNotFound
	}
	return record, nil
}

func channelSettingsFrom(record model.ChannelConfig, policy channel.Policy) (channel.Settings, error) {
	secret, err := decryptSecret(record.Secret)
	if err != nil {
		return channel.Settings{}, err
	}
	accessKeyID, err := decryptSecret(record.AccessKeyID)
	if err != nil {
		return channel.Settings{}, err
	}
	accessKeySecret, err := decryptSecret(record.AccessKeySecret)
	if err != nil {
		return channel.Settings{}, err
	}
	return channel.Settings{
		Code:            record.Code,
		Type:            record.Type,
		Provider:        record.Provider,
		Endpoint:        record.Endpoint,
		Secret:          secret,
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		SignName:        record.SignName,
		TemplateID:      record.TemplateID,
		Region:          record.Region,
		SDKAppID:        record.SDKAppID,
		Policy:          policy,
	}, nil
}

// Create 新建通道配置
func (s *channelService) Create(ctx context.Context, input model.ChannelInput) (model.ChannelConfig, error) {
	record := model.ChannelConfig{}
	if err := validateChannelInput(input); err != nil {
		return record, err
	}
	db := global.KMA_DB.WithContext(ctx)
	var count int64
	if err := db.Model(new(model.ChannelConfig)).Where("code = ?", input.Code).Count(&count).Error; err != nil {
		return record, err
	}
	if count > 0 {
		return record, ErrChannelCodeExists
	}
	record = model.ChannelConfig{
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		Type: input.Type, Provider: input.Provider, Endpoint: strings.TrimSpace(input.Endpoint),
		SignName: input.SignName, TemplateID: input.TemplateID, Region: input.Region, SDKAppID: input.SDKAppID,
		Enabled: input.Enabled, RateLimitPerMin: input.RateLimitPerMin, IsDefault: input.IsDefault,
		Remark: input.Remark,
	}
	if err := applyChannelSecrets(&record, input); err != nil {
		return record, err
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		return clearOtherDefaults(tx, record)
	}); err != nil {
		return record, err
	}
	return record, nil
}

// Update 更新通道配置。密钥字段留空表示保持原值，避免脱敏回显覆盖真实密钥。
func (s *channelService) Update(ctx context.Context, input model.ChannelInput) (model.ChannelConfig, error) {
	var record model.ChannelConfig
	if input.ID == 0 {
		return record, errors.New("缺少通道ID")
	}
	if err := validateChannelInput(input); err != nil {
		return record, err
	}
	db := global.KMA_DB.WithContext(ctx)
	if err := db.First(&record, input.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return record, ErrChannelNotFound
		}
		return record, err
	}
	var count int64
	if err := db.Model(new(model.ChannelConfig)).
		Where("code = ? AND id <> ?", input.Code, input.ID).Count(&count).Error; err != nil {
		return record, err
	}
	if count > 0 {
		return record, ErrChannelCodeExists
	}

	record.Code = strings.TrimSpace(input.Code)
	record.Name = strings.TrimSpace(input.Name)
	record.Type = input.Type
	record.Provider = input.Provider
	record.Endpoint = strings.TrimSpace(input.Endpoint)
	record.SignName = input.SignName
	record.TemplateID = input.TemplateID
	record.Region = input.Region
	record.SDKAppID = input.SDKAppID
	record.Enabled = input.Enabled
	record.RateLimitPerMin = input.RateLimitPerMin
	record.IsDefault = input.IsDefault
	record.Remark = input.Remark
	if err := applyChannelSecrets(&record, input); err != nil {
		return record, err
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("dept_id", "created_by").Save(&record).Error; err != nil {
			return err
		}
		return clearOtherDefaults(tx, record)
	}); err != nil {
		return record, err
	}
	return record, nil
}

// Delete 删除通道配置
func (s *channelService) Delete(ctx context.Context, id uint) error {
	if id == 0 {
		return errors.New("缺少通道ID")
	}
	return global.KMA_DB.WithContext(ctx).Where("id = ?", id).Delete(new(model.ChannelConfig)).Error
}

// List 分页查询通道配置，密钥一律脱敏
func (s *channelService) List(ctx context.Context, search model.ChannelSearch) ([]model.ChannelView, int64, error) {
	limit, offset := search.LimitOffset()
	db := global.KMA_DB.WithContext(ctx).Model(new(model.ChannelConfig))
	if search.Type != "" {
		db = db.Where("type = ?", search.Type)
	}
	if search.Enabled != nil {
		db = db.Where("enabled = ?", *search.Enabled)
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
	var records []model.ChannelConfig
	if err := db.Order("id DESC").Find(&records).Error; err != nil {
		return nil, 0, err
	}
	views := make([]model.ChannelView, 0, len(records))
	for _, record := range records {
		views = append(views, maskChannel(record))
	}
	return views, total, nil
}

// Test 通道连通性测试，直接走真实通道实现发一条测试内容
func (s *channelService) Test(ctx context.Context, input model.ChannelTest) error {
	var record model.ChannelConfig
	err := global.KMA_DB.WithContext(ctx).Where("code = ?", input.Code).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrChannelNotFound
	}
	if err != nil {
		return err
	}
	runtime := RuntimeConfig()
	settings, err := channelSettingsFrom(record, channel.Policy{
		Timeout:            time.Duration(runtime.DeliveryTimeout) * time.Second,
		HostWhitelist:      splitList(runtime.WebhookHostWhitelist),
		DenyPrivateNetwork: runtime.WebhookDenyPrivateNetwork,
	})
	if err != nil {
		return err
	}
	sender, err := channel.Get(record.Type)
	if err != nil {
		return err
	}
	target, err := channelTestTarget(ctx, record, input.Receiver)
	if err != nil {
		return recordChannelTest(ctx, record, err)
	}
	if err = sender.Validate(target, settings); err != nil {
		return recordChannelTest(ctx, record, err)
	}
	body := strings.TrimSpace(input.Content)
	if body == "" {
		body = "这是一条来自 kumo-admin 通知中心的连通性测试消息。"
	}
	content := channel.Content{
		Category: model.CategorySystem,
		Title:    "通知通道连通性测试",
		Body:     body,
		Payload:  map[string]any{"content": body},
	}
	if record.Type == model.ChannelInApp {
		err = sendInAppConnectivityTest(ctx, sender, record, target, content)
	} else {
		err = sender.Send(ctx, target, settings, content)
	}
	return recordChannelTest(ctx, record, err)
}

func sendInAppConnectivityTest(
	ctx context.Context,
	sender channel.Sender,
	config model.ChannelConfig,
	target channel.Target,
	content channel.Content,
) error {
	const templateCode = "system_notice"

	tpl, err := loadTemplateByCode(ctx, templateCode)
	if err != nil {
		return err
	}
	vars := map[string]any{
		"title":   content.Title,
		"content": content.Body,
	}
	rendered, err := renderTemplate(tpl, model.ChannelInApp, vars)
	if err != nil {
		return err
	}

	message := model.Message{
		BizKey:       fmt.Sprintf("notify:channel-connectivity:%s:%s", config.Code, uuid.NewString()),
		TemplateCode: tpl.Code,
		Category:     tpl.Category,
		Title:        rendered.Title,
		Payload:      varsToJSON(vars),
		BizType:      "notify_channel_connectivity_test",
		BizID:        config.Code,
		Priority:     model.PriorityNormal,
	}
	delivery := model.Delivery{
		Channel:      model.ChannelInApp,
		ReceiverKey:  receiverKeyOf(model.ReceiverUser, target.UserID, ""),
		ReceiverType: model.ReceiverUser,
		ReceiverID:   target.UserID,
		ChannelCode:  config.Code,
		Status:       model.DeliveryQueued,
	}
	if err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if createErr := tx.Create(&message).Error; createErr != nil {
			return createErr
		}
		delivery.MessageID = message.ID
		return tx.Create(&delivery).Error
	}); err != nil {
		return err
	}

	content.MessageID = message.ID
	content.DeliveryID = delivery.ID
	content.Title = rendered.Title
	content.Body = rendered.Body
	err = sender.Send(ctx, target, channel.Settings{}, content)
	now := time.Now().UTC()
	updates := map[string]any{
		"attempt": 1,
		"sent_at": now,
		"status":  model.DeliverySuccess,
		"error":   "",
	}
	if err != nil {
		updates["sent_at"] = nil
		updates["status"] = model.DeliveryFailed
		updates["error"] = truncateError(err.Error())
	}
	if updateErr := global.KMA_DB.WithContext(ctx).Model(new(model.Delivery)).
		Where("id = ?", delivery.ID).
		Updates(updates).Error; updateErr != nil {
		return updateErr
	}
	return err
}

func channelTestTarget(ctx context.Context, record model.ChannelConfig, receiver string) (channel.Target, error) {
	addr := strings.TrimSpace(receiver)
	if record.Type != model.ChannelInApp {
		if addr == "" {
			addr = record.Endpoint
		}
		return channel.Target{Type: receiverTypeOf(record.Type), Addr: addr}, nil
	}

	parsed, err := strconv.ParseUint(addr, 10, 64)
	if err != nil || parsed == 0 {
		return channel.Target{}, errors.New("请选择站内信通知人")
	}
	userID := uint(parsed)
	var count int64
	if err = global.KMA_DB.WithContext(ctx).Model(new(system.SysUser)).Where("id = ?", userID).Count(&count).Error; err != nil {
		return channel.Target{}, err
	}
	if count == 0 {
		return channel.Target{}, errors.New("所选站内信通知人不存在")
	}
	return channel.Target{Type: model.ReceiverUser, UserID: userID}, nil
}

func recordChannelTest(ctx context.Context, record model.ChannelConfig, testErr error) error {
	now := time.Now().UTC()
	_ = global.KMA_DB.WithContext(ctx).Model(new(model.ChannelConfig)).
		Where("id = ?", record.ID).
		Updates(map[string]any{"last_tested_at": now, "last_test_succeeded": testErr == nil}).Error
	return testErr
}

func receiverTypeOf(channelType string) string {
	switch channelType {
	case model.ChannelEmail:
		return model.ReceiverEmail
	case model.ChannelSMS:
		return model.ReceiverPhone
	case model.ChannelWebhook:
		return model.ReceiverWebhook
	default:
		return model.ReceiverUser
	}
}

func validateChannelInput(input model.ChannelInput) error {
	if !model.IsValidChannel(input.Type) {
		return fmt.Errorf("%w: %s", ErrInvalidChannel, input.Type)
	}
	switch input.Type {
	case model.ChannelWebhook:
		if input.Provider != "" && !model.IsValidWebhookProvider(input.Provider) {
			return fmt.Errorf("%w: %s", ErrInvalidProvider, input.Provider)
		}
		if strings.TrimSpace(input.Endpoint) == "" {
			return errors.New("webhook 通道必须填写地址")
		}
	case model.ChannelSMS:
		if !model.IsValidSMSProvider(input.Provider) {
			return fmt.Errorf("%w: %s", ErrInvalidProvider, input.Provider)
		}
		if strings.TrimSpace(input.SignName) == "" || strings.TrimSpace(input.TemplateID) == "" {
			return errors.New("短信通道必须填写签名与模板ID")
		}
	}
	return nil
}

func applyChannelSecrets(record *model.ChannelConfig, input model.ChannelInput) error {
	if value := strings.TrimSpace(input.Secret); value != "" {
		encrypted, err := encryptSecret(value)
		if err != nil {
			return err
		}
		record.Secret = encrypted
	}
	if value := strings.TrimSpace(input.AccessKeyID); value != "" {
		encrypted, err := encryptSecret(value)
		if err != nil {
			return err
		}
		record.AccessKeyID = encrypted
	}
	if value := strings.TrimSpace(input.AccessKeySecret); value != "" {
		encrypted, err := encryptSecret(value)
		if err != nil {
			return err
		}
		record.AccessKeySecret = encrypted
	}
	return nil
}

func clearOtherDefaults(tx *gorm.DB, record model.ChannelConfig) error {
	if !record.IsDefault {
		return nil
	}
	return tx.Model(new(model.ChannelConfig)).
		Where("type = ? AND id <> ?", record.Type, record.ID).
		Update("is_default", false).Error
}

func maskChannel(record model.ChannelConfig) model.ChannelView {
	return model.ChannelView{
		ChannelConfig:         record,
		SecretMasked:          maskSecret(record.Secret),
		AccessKeyIDMasked:     maskSecret(record.AccessKeyID),
		AccessKeySecretMasked: maskSecret(record.AccessKeySecret),
	}
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

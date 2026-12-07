package service

import "errors"

var (
	ErrTemplateNotFound   = errors.New("消息模板不存在")
	ErrTemplateDisabled   = errors.New("消息模板已停用")
	ErrTemplateConflict   = errors.New("模板已被其他操作更新，请刷新后重试")
	ErrTemplateCodeExists = errors.New("模板编码已存在")
	ErrMessageNotFound    = errors.New("消息不存在")
	ErrDeliveryNotFound   = errors.New("投递记录不存在")
	ErrChannelNotFound    = errors.New("通道配置不存在")
	ErrChannelCodeExists  = errors.New("通道编码已存在")
	ErrChannelDisabled    = errors.New("通道已停用")
	ErrNoReceiver         = errors.New("消息没有可投递的接收人")
	ErrTooManyReceivers   = errors.New("接收人数量超过单条消息上限")
	ErrRecallForbidden    = errors.New("只有消息发送者或管理员可以撤回消息")
	ErrAlreadyRecalled    = errors.New("消息已被撤回")
	ErrInvalidCategory    = errors.New("不支持的消息分类")
	ErrInvalidChannel     = errors.New("不支持的投递通道")
	ErrInvalidProvider    = errors.New("不支持的通道厂商")
	ErrMissingVars        = errors.New("模板必填变量缺失")
	ErrWebhookBlocked     = errors.New("webhook 地址不在白名单内或指向内网地址")
)

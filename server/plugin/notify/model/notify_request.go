package model

import (
	"time"

	"github.com/kumo-group/koauth/model/common"
	"gorm.io/datatypes"
)

// TemplateInput 模板创建与更新入参
type TemplateInput struct {
	ID               uint           `json:"ID" form:"ID"`
	Code             string         `json:"code" form:"code" binding:"required"`
	Name             string         `json:"name" form:"name" binding:"required"`
	Category         string         `json:"category" form:"category" binding:"required"`
	Channels         []string       `json:"channels" form:"channels"`
	TitleTpl         string         `json:"titleTpl" form:"titleTpl" binding:"required"`
	BodyTpl          string         `json:"bodyTpl" form:"bodyTpl"`
	ChannelOverrides datatypes.JSON `json:"channelOverrides" form:"channelOverrides" swaggertype:"object"`
	Vars             datatypes.JSON `json:"vars" form:"vars" swaggertype:"array,object"`
	Description      string         `json:"description" form:"description"`
	Enabled          bool           `json:"enabled" form:"enabled"`
	Version          uint64         `json:"version" form:"version"`
}

// TemplateSearch 模板列表查询
type TemplateSearch struct {
	Category string `json:"category" form:"category"`
	Channel  string `json:"channel" form:"channel"`
	Enabled  *bool  `json:"enabled" form:"enabled"`
	common.PageInfo
}

// TemplatePreview 模板渲染预览
type TemplatePreview struct {
	Code     string         `json:"code" form:"code"`
	TitleTpl string         `json:"titleTpl" form:"titleTpl"`
	BodyTpl  string         `json:"bodyTpl" form:"bodyTpl"`
	Channel  string         `json:"channel" form:"channel"`
	Vars     datatypes.JSON `json:"vars" form:"vars" swaggertype:"object"`
}

// TemplateTest 模板测试发送入参
type TemplateTest struct {
	ID          uint           `json:"ID" form:"ID" binding:"required"`
	ChannelCode string         `json:"channelCode" form:"channelCode" binding:"required"`
	Receiver    string         `json:"receiver" form:"receiver"`
	Vars        datatypes.JSON `json:"vars" form:"vars" swaggertype:"object"`
}

// TemplateTestFormQuery 模板测试动态表单查询参数
type TemplateTestFormQuery struct {
	ID          uint   `json:"ID" form:"ID" binding:"required"`
	ChannelCode string `json:"channelCode" form:"channelCode"`
}

// InboxSearch 我的站内信查询
type InboxSearch struct {
	Category string     `json:"category" form:"category"`
	Unread   *bool      `json:"unread" form:"unread"`
	StartAt  *time.Time `json:"startAt" form:"startAt"`
	EndAt    *time.Time `json:"endAt" form:"endAt"`
	common.PageInfo
}

// InboxIDs 站内信批量操作入参
type InboxIDs struct {
	IDs []uint `json:"IDs" form:"IDs" binding:"required"`
}

// InboxMarkAll 全部已读，可按分类
type InboxMarkAll struct {
	Category string `json:"category" form:"category"`
}

// MessageRecall 撤回消息
type MessageRecall struct {
	MessageID uint   `json:"messageID" form:"messageID" binding:"required"`
	Reason    string `json:"reason" form:"reason"`
}

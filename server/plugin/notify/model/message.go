package model

import (
	"time"

	"github.com/kumo-group/koauth/pkg/gorm"
	"gorm.io/datatypes"
)

// Template 消息模板。code 是业务方引用的稳定标识。
type Template struct {
	gorm.KMA_MODEL
	Code             string         `json:"code" gorm:"size:128;not null;uniqueIndex;comment:模板编码"`
	Name             string         `json:"name" gorm:"size:128;not null;comment:模板名称"`
	Category         string         `json:"category" gorm:"size:32;not null;index;comment:消息分类"`
	Channels         datatypes.JSON `json:"channels" gorm:"type:json;comment:允许的通道" swaggertype:"array,string"`
	TitleTpl         string         `json:"titleTpl" gorm:"size:512;not null;comment:标题模板"`
	BodyTpl          string         `json:"bodyTpl" gorm:"type:text;comment:正文模板"`
	ChannelOverrides datatypes.JSON `json:"channelOverrides" gorm:"type:json;comment:各通道标题正文覆盖" swaggertype:"object"`
	Vars             datatypes.JSON `json:"vars" gorm:"type:json;comment:变量声明" swaggertype:"array,object"`
	Description      string         `json:"description" gorm:"size:512;comment:模板说明"`
	Enabled          bool           `json:"enabled" gorm:"not null;index;comment:是否启用"`
	Version          uint64         `json:"version" gorm:"not null;default:1;comment:乐观锁版本"`
}

func (Template) TableName() string { return "kma_notify_templates" }

// TemplateVar 模板变量声明，存于 Template.Vars
type TemplateVar struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Example  string `json:"example"`
}

// ChannelOverride 单个通道的标题与正文覆盖，存于 Template.ChannelOverrides
type ChannelOverride struct {
	TitleTpl string `json:"titleTpl"`
	BodyTpl  string `json:"bodyTpl"`
}

// Message 一次业务事件产生的消息。biz_key 唯一，承担幂等职责。
type Message struct {
	gorm.KMA_MODEL
	BizKey       string         `json:"bizKey" gorm:"size:191;not null;uniqueIndex;comment:业务幂等键"`
	TemplateCode string         `json:"templateCode" gorm:"size:128;not null;index;comment:模板编码"`
	Category     string         `json:"category" gorm:"size:32;not null;index;comment:消息分类"`
	Title        string         `json:"title" gorm:"size:512;not null;comment:渲染后的标题"`
	Payload      datatypes.JSON `json:"payload" gorm:"type:json;comment:渲染变量" swaggertype:"object"`
	SenderID     uint           `json:"senderID" gorm:"not null;default:0;index;comment:发送者用户ID,0为系统"`
	BizType      string         `json:"bizType" gorm:"size:64;index;comment:业务对象类型"`
	BizID        string         `json:"bizID" gorm:"size:64;index;comment:业务对象ID"`
	Link         string         `json:"link" gorm:"size:512;comment:前端跳转地址"`
	Priority     string         `json:"priority" gorm:"size:16;not null;default:normal;comment:优先级"`
	RecalledAt   *time.Time     `json:"recalledAt" gorm:"index;comment:撤回时间"`
	RecallReason string         `json:"recallReason" gorm:"size:512;comment:撤回原因"`
	CreatedBy    uint           `json:"createdBy" gorm:"column:created_by;comment:创建者"`
	UpdatedBy    uint           `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
	DeletedBy    uint           `json:"deletedBy" gorm:"column:deleted_by;comment:删除者"`
	DeptId       uint           `json:"deptId" gorm:"column:dept_id;comment:归属部门(数据权限)"`
}

func (Message) TableName() string { return "kma_notify_messages" }

// Recalled 消息是否已撤回
func (m Message) Recalled() bool { return m.RecalledAt != nil }

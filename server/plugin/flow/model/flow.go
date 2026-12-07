// 自动生成模板Flow
package model

import (
	"github.com/google/uuid"
	"github.com/kumo-group/koauth/pkg/gorm"
)

// 流程管理 结构体  Flow
type Flow struct {
	gorm.KMA_MODEL
	Name             string    `json:"name" form:"name" gorm:"column:name;comment:name;" binding:"required"` //流程名称
	Code             string    `json:"code" form:"code" gorm:"column:code;size:100;uniqueIndex"`
	Category         string    `json:"category" form:"category" gorm:"column:category;size:100;index"`
	UUID             uuid.UUID `json:"uuid" form:"uuid" gorm:"column:uuid;type:char(36);comment:uuid;uniqueIndex"`
	Desc             string    `json:"desc" form:"desc" gorm:"column:desc;comment:流程介绍;"`
	Enabled          bool      `json:"enabled" form:"enabled" gorm:"column:enabled;not null"`
	DraftVersionID   uint      `json:"draftVersionID" form:"draftVersionID" gorm:"column:draft_version_id"`
	CurrentVersionID uint      `json:"currentVersionID" form:"currentVersionID" gorm:"column:current_version_id;index"`
}

// TableName 流程管理 Flow自定义表名 ai_flow
func (Flow) TableName() string {
	return "kma_flow"
}

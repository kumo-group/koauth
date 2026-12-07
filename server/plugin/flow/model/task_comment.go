package model

import (
	"github.com/google/uuid"
	"github.com/kumo-group/koauth/pkg/gorm"
)

// FlowTaskComment records each CC comment as an immutable timeline event.
type FlowTaskComment struct {
	gorm.KMA_MODEL
	WorkUUID uuid.UUID `json:"workUUID" gorm:"column:work_uuid;type:char(36);not null;index:idx_flow_task_comment_work,priority:1"`
	TaskID   uint      `json:"taskID" gorm:"column:task_id;not null;index:idx_flow_task_comment_task"`
	StepID   uint      `json:"stepID" gorm:"column:step_id;not null;index"`
	UserID   uint      `json:"userID" gorm:"column:user_id;not null;index"`
	Content  string    `json:"content" gorm:"column:content;type:text;not null"`
}

func (FlowTaskComment) TableName() string {
	return "kma_flow_task_comment"
}

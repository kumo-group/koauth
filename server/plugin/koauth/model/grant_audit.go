package model

import (
	"time"

	"github.com/google/uuid"
)

type GrantAudit struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uuid.UUID `json:"user_id" gorm:"type:char(36);not null;index"`
	AppID      uuid.UUID `json:"app_id" gorm:"type:char(36);not null;index"`
	Action     string    `json:"action" gorm:"size:16;not null"`
	BeforeData string    `json:"before_data" gorm:"type:text"`
	AfterData  string    `json:"after_data" gorm:"type:text"`
	OperatorID string    `json:"operator_id" gorm:"size:64;not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"not null"`
}

func (GrantAudit) TableName() string { return "ko_user_app_grant_audit" }

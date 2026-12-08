package model

import (
	"time"

	"github.com/google/uuid"
)

type UserAudit struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uuid.UUID `json:"user_id" gorm:"type:char(36);not null;index"`
	OperatorID string    `json:"operator_id" gorm:"size:64;not null"`
	Action     string    `json:"action" gorm:"size:32;not null"`
	FromStatus int       `json:"from_status" gorm:"not null"`
	ToStatus   int       `json:"to_status" gorm:"not null"`
	Remark     string    `json:"remark" gorm:"size:512"`
	CreatedAt  time.Time `json:"created_at" gorm:"not null"`
}

func (UserAudit) TableName() string { return "ko_user_audit" }

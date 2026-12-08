package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	PermissionStatusActive   = "active"
	PermissionStatusDisabled = "disabled"
)

type Permission struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	AppID       uuid.UUID `json:"app_id" gorm:"type:char(36);not null;uniqueIndex:uk_ko_app_permission,priority:1"`
	Code        string    `json:"code" gorm:"size:128;not null;uniqueIndex:uk_ko_app_permission,priority:2"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Description string    `json:"description" gorm:"size:512"`
	Status      string    `json:"status" gorm:"size:16;not null;index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Permission) TableName() string { return "ko_app_permission" }

package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	GrantStatusActive  = "active"
	GrantStatusRevoked = "revoked"
	GrantActionGrant   = "grant"
	GrantActionUpdate  = "update"
	GrantActionRevoke  = "revoke"
)

type Grant struct {
	ID          uuid.UUID      `json:"id" gorm:"primaryKey;type:char(36)"`
	UserID      uuid.UUID      `json:"user_id" gorm:"type:char(36);not null;uniqueIndex:uk_ko_user_app_grant,priority:1"`
	AppID       uuid.UUID      `json:"app_id" gorm:"type:char(36);not null;uniqueIndex:uk_ko_user_app_grant,priority:2"`
	Permissions []string       `json:"permissions" gorm:"serializer:json"`
	Attributes  map[string]any `json:"attributes" gorm:"serializer:json"`
	Quota       map[string]any `json:"quota" gorm:"serializer:json"`
	Status      string         `json:"status" gorm:"size:16;not null;index"`
	ExpiresAt   *time.Time     `json:"expires_at"`
	CreatedBy   string         `json:"created_by" gorm:"size:64;not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

func (Grant) TableName() string { return "ko_user_app_grant" }

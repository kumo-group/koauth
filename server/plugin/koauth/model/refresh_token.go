package model

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID          uuid.UUID  `json:"id" gorm:"primaryKey;type:char(36)"`
	TokenHash   string     `json:"-" gorm:"size:64;not null;uniqueIndex"`
	FamilyID    uuid.UUID  `json:"family_id" gorm:"type:char(36);not null;index"`
	UserID      uuid.UUID  `json:"user_id" gorm:"type:char(36);not null;index"`
	AppID       uuid.UUID  `json:"app_id" gorm:"type:char(36);not null;index"`
	ClientID    string     `json:"client_id" gorm:"size:64;not null;index"`
	SessionID   *uuid.UUID `json:"session_id" gorm:"type:char(36)"`
	Scope       []string   `json:"scope" gorm:"serializer:json"`
	AuthVersion int        `json:"auth_version" gorm:"not null"`
	ExpiresAt   time.Time  `json:"expires_at" gorm:"not null"`
	UsedAt      *time.Time `json:"used_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (RefreshToken) TableName() string { return "ko_refresh_token" }

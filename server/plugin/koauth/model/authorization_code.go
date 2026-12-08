package model

import (
	"time"

	"github.com/google/uuid"
)

type AuthorizationCode struct {
	ID            uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	CodeHash      string    `json:"-" gorm:"size:64;not null;uniqueIndex"`
	UserID        uuid.UUID `json:"user_id" gorm:"type:char(36);not null;index"`
	ClientID      string    `json:"client_id" gorm:"size:64;not null;index"`
	AppID         uuid.UUID `json:"app_id" gorm:"type:char(36);not null;index"`
	RedirectURI   string    `json:"redirect_uri" gorm:"size:512;not null"`
	Scope         []string  `json:"scope" gorm:"serializer:json"`
	State         string    `json:"state" gorm:"size:512"`
	CodeChallenge string    `json:"-" gorm:"size:128;not null"`
	ExpiresAt     time.Time  `json:"expires_at" gorm:"not null"`
	UsedAt        *time.Time `json:"used_at"`
	SessionID     *uuid.UUID `json:"session_id" gorm:"type:char(36)"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (AuthorizationCode) TableName() string { return "ko_authorization_code" }

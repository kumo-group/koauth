package model

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID          uuid.UUID  `json:"id" gorm:"primaryKey;type:char(36)"`
	UserID      uuid.UUID  `json:"user_id" gorm:"type:char(36);not null;index"`
	TokenHash   string     `json:"-" gorm:"size:64;not null;uniqueIndex"`
	AuthVersion int        `json:"auth_version" gorm:"not null"`
	ExpiresAt   time.Time  `json:"expires_at" gorm:"not null"`
	RevokedAt   *time.Time `json:"revoked_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (Session) TableName() string { return "ko_session" }

package model

import "time"

type RevokedJTI struct {
	JTI       string    `json:"jti" gorm:"primaryKey;size:64"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null;index"`
	CreatedAt time.Time `json:"created_at"`
}

func (RevokedJTI) TableName() string { return "ko_revoked_jti" }

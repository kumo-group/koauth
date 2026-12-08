package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	UserStatusPending  = 1
	UserStatusActive   = 2
	UserStatusRejected = 3
	UserStatusDisabled = 4
)

type User struct {
	ID              uuid.UUID      `json:"id" gorm:"primaryKey;type:char(36)"`
	Email           string         `json:"email" gorm:"size:255;not null;uniqueIndex"`
	EmailVerifiedAt *time.Time     `json:"email_verified_at"`
	PasswordHash    string         `json:"-" gorm:"size:255;not null"`
	DisplayName     string         `json:"display_name" gorm:"size:128;not null"`
	AvatarURL       string         `json:"avatar_url" gorm:"size:512"`
	Phone           string         `json:"phone" gorm:"size:32"`
	Status          int            `json:"status" gorm:"not null;index"`
	AuditRemark     string         `json:"audit_remark" gorm:"size:512"`
	AuditedBy       string         `json:"audited_by" gorm:"size:64"`
	AuditedAt       *time.Time     `json:"audited_at"`
	AuthVersion     int            `json:"auth_version" gorm:"not null;default:1"`
	LastLoginAt     *time.Time     `json:"last_login_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

func (User) TableName() string { return "ko_user" }

type PublicUser struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	DisplayName     string     `json:"display_name"`
	AvatarURL       string     `json:"avatar_url"`
	Phone           string     `json:"phone"`
	Status          int        `json:"status"`
	AuditRemark     string     `json:"audit_remark"`
	AuditedBy       string     `json:"audited_by"`
	AuditedAt       *time.Time `json:"audited_at"`
	AuthVersion     int        `json:"auth_version"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) Public() PublicUser {
	return PublicUser{
		ID:              u.ID,
		Email:           u.Email,
		EmailVerifiedAt: u.EmailVerifiedAt,
		DisplayName:     u.DisplayName,
		AvatarURL:       u.AvatarURL,
		Phone:           u.Phone,
		Status:          u.Status,
		AuditRemark:     u.AuditRemark,
		AuditedBy:       u.AuditedBy,
		AuditedAt:       u.AuditedAt,
		AuthVersion:     u.AuthVersion,
		LastLoginAt:     u.LastLoginAt,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}

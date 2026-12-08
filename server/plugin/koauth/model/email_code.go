package model

import "time"

const (
	EmailPurposeRegister = "register"
	EmailPurposeReset    = "reset"
)

type EmailCode struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	Email     string     `json:"email" gorm:"size:255;not null;index:idx_ko_email_code_lookup,priority:1"`
	Purpose   string     `json:"purpose" gorm:"size:16;not null;index:idx_ko_email_code_lookup,priority:2"`
	CodeHash  string     `json:"-" gorm:"size:64;not null"`
	ExpiresAt time.Time  `json:"expires_at" gorm:"not null"`
	Attempts  int        `json:"attempts" gorm:"not null"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at" gorm:"index:idx_ko_email_code_lookup,priority:3"`
}

func (EmailCode) TableName() string { return "ko_email_code" }

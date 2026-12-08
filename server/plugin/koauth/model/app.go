package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	AppStatusActive   = "active"
	AppStatusDisabled = "disabled"
)

type App struct {
	ID          uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	AppKey      string    `json:"app_key" gorm:"size:64;not null;uniqueIndex"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Description string    `json:"description" gorm:"size:512"`
	Status      string    `json:"status" gorm:"size:16;not null;index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (App) TableName() string { return "ko_app" }

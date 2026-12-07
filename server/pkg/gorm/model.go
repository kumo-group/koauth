package gorm

import (
	"time"

	gormdb "gorm.io/gorm"
)

type KMA_MODEL struct {
	ID        uint `gorm:"primarykey" json:"ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gormdb.DeletedAt `gorm:"index" json:"-"`
}

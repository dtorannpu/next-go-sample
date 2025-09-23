package model

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	ID          uint64 `gorm:"primaryKey"`
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

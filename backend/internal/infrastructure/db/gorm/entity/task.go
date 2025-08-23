package entity

import (
	"gorm.io/gorm"
)

type Task struct {
	ID uint64 `gorm:"primaryKey;autoIncrement"`
	gorm.Model
	Title       string `gorm:"column:title;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:text"`
}

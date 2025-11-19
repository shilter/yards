package models

import (
	"time"
	"gorm.io/gorm"
)

type Yard struct {
	ID        uint           `gorm:"primaryKey"`
	Code      string         `gorm:"unique;not null"`
	Name      string
	Blocks    []Block
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

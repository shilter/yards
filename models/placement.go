package models

import (
	"time"
	"gorm.io/gorm"
)

type Placement struct {
	gorm.Model
	YardID          uint
	BlockID         uint
	ContainerNumber string `gorm:"index;not null"`
	Slot            int
	Row             int
	Tier            int
	Size            int
	Height          float32
	Type            string
	PlacedAt        time.Time
	PickedUpAt      *time.Time
}

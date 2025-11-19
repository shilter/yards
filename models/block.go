package models

import "gorm.io/gorm"

type Block struct {
	gorm.Model
	YardID uint   `gorm:"index"`
	Code   string `gorm:"not null"`
	Slots  int
	Rows   int
	Tiers  int
}

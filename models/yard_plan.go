package models

import "gorm.io/gorm"

type YardPlan struct {
	gorm.Model
	YardID   uint
	BlockID  uint
	SlotFrom int
	SlotTo   int
	RowFrom  int
	RowTo    int
	Size     int
	Height   float32
	Type     string
}

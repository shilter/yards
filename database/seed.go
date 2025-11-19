package database

import (
	"fmt"
	"yards/models"
)

func Seed() {
	db := Database

	var count int64
	db.Model(&models.Yard{}).Count(&count)
	if count > 0 {
		fmt.Println("Seed skipped, data already exists.")
		return
	}

	yard := models.Yard{
		Code: "Y1",
		Name: "Main Yard",
	}
	db.Create(&yard)

	blocks := []models.Block{
		{YardID: yard.ID, Code: "A", Slots: 20, Rows: 5, Tiers: 3},
		{YardID: yard.ID, Code: "B", Slots: 15, Rows: 4, Tiers: 3},
		{YardID: yard.ID, Code: "C", Slots: 25, Rows: 6, Tiers: 4},
	}

	db.Create(&blocks)

	plans := []models.YardPlan{
		{YardID: yard.ID, BlockID: blocks[0].ID, SlotFrom: 3, SlotTo: 4, RowFrom: 1, RowTo: 2, Size: 20, Height: 8.6, Type: "RESERVED"},
		{YardID: yard.ID, BlockID: blocks[1].ID, SlotFrom: 10, SlotTo: 12, RowFrom: 3, RowTo: 3, Size: 40, Height: 9.6, Type: "MAINTENANCE"},
	}

	db.Create(&plans)

	fmt.Println("Database seeded successfully!")
}

package repository

import (
	"time"
	"yards/models"
	"gorm.io/gorm"
)

type PlacementRepository struct {
	DB *gorm.DB
}

func NewPlacementRepository(db *gorm.DB) *PlacementRepository { return &PlacementRepository{DB: db} }

func (r *PlacementRepository) GetByID(id uint) (*models.Placement, error) {
	var p models.Placement
	if err := r.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlacementRepository) List(offset, limit int) ([]models.Placement, int64, error) {
	var list []models.Placement
	var total int64
	r.DB.Model(&models.Placement{}).Count(&total)
	if err := r.DB.Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *PlacementRepository) Create(p *models.Placement) error { return r.DB.Create(p).Error }

func (r *PlacementRepository) Delete(id uint) error { return r.DB.Delete(&models.Placement{}, id).Error }

func (r *PlacementRepository) CountOccupied(blockID uint, slot, row, tier int) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Placement{}).
		Where("block_id = ? AND slot = ? AND row = ? AND tier = ? AND picked_up_at IS NULL",
			blockID, slot, row, tier).
		Count(&count).Error
	return count, err
}

func (r *PlacementRepository) GetActiveByContainer(yardID uint, containerNumber string) (*models.Placement, error) {
	var p models.Placement
	err := r.DB.
		Where("yard_id = ? AND container_number = ? AND picked_up_at IS NULL",
			yardID, containerNumber).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlacementRepository) UpdatePickup(id uint, pickedAt *time.Time) error {
	return r.DB.Model(&models.Placement{}).
		Where("id = ?", id).
		Update("picked_up_at", pickedAt).Error
}

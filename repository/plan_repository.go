package repository

import (
	"yards/models"
	"gorm.io/gorm"
)

type PlanRepository struct {
	DB *gorm.DB
}

func NewPlanRepository(db *gorm.DB) *PlanRepository { return &PlanRepository{DB: db} }

func (r *PlanRepository) GetByID(id uint) (*models.YardPlan, error) {
	var p models.YardPlan
	if err := r.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PlanRepository) List(offset, limit int) ([]models.YardPlan, int64, error) {
	var list []models.YardPlan
	var total int64
	r.DB.Model(&models.YardPlan{}).Count(&total)
	if err := r.DB.Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *PlanRepository) Create(p *models.YardPlan) error { return r.DB.Create(p).Error }

func (r *PlanRepository) Update(p *models.YardPlan) error { return r.DB.Save(p).Error }

func (r *PlanRepository) Delete(id uint) error { return r.DB.Delete(&models.YardPlan{}, id).Error }

func (r *PlanRepository) CountOverlap(blockID uint, slot, row int) (int64, error) {
	var count int64
	err := r.DB.
		Model(&models.YardPlan{}).
		Where("block_id = ? AND slot_from <= ? AND slot_to >= ? AND row_from <= ? AND row_to >= ?",
			blockID, slot, slot, row, row).
		Count(&count).Error
	return count, err
}

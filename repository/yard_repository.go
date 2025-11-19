package repository

import (
	"yards/models"
	"gorm.io/gorm"
)

type YardRepository struct {
	DB *gorm.DB
}

func NewYardRepository(db *gorm.DB) *YardRepository {
	return &YardRepository{DB: db}
}

func (r *YardRepository) GetByID(id uint) (*models.Yard, error) {
	var y models.Yard
	if err := r.DB.Preload("Blocks").First(&y, id).Error; err != nil {
		return nil, err
	}
	return &y, nil
}

func (r *YardRepository) GetByCode(code string) (*models.Yard, error) {
	var yard models.Yard
	err := r.DB.Preload("Blocks").Where("code = ?", code).First(&yard).Error
	if err != nil {
		return nil, err
	}
	return &yard, nil
}

func (r *YardRepository) List(offset, limit int) ([]models.Yard, int64, error) {
	var list []models.Yard
	var total int64
	q := r.DB.Model(&models.Yard{})
	q.Count(&total)
	if err := r.DB.Preload("Blocks").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *YardRepository) Create(y *models.Yard) error {
	return r.DB.Create(y).Error
}

func (r *YardRepository) Update(y *models.Yard) error {
	return r.DB.Save(y).Error
}

func (r *YardRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Yard{}, id).Error
}

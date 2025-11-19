package repository

import (
	"yards/models"
	"gorm.io/gorm"
)

type BlockRepository struct {
	DB *gorm.DB
}

func NewBlockRepository(db *gorm.DB) *BlockRepository { return &BlockRepository{DB: db} }

func (r *BlockRepository) GetByID(id uint) (*models.Block, error) {
	var b models.Block
	if err := r.DB.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BlockRepository) GetByCode(yardID uint, code string) (*models.Block, error) {
	var b models.Block
	if err := r.DB.Where("yard_id = ? AND code = ?", yardID, code).First(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BlockRepository) ListByYard(yardID uint) ([]models.Block, error) {
	var list []models.Block
	if err := r.DB.Where("yard_id = ?", yardID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *BlockRepository) List(offset, limit int) ([]models.Block, int64, error) {
	var list []models.Block
	var total int64
	r.DB.Model(&models.Block{}).Count(&total)
	if err := r.DB.Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *BlockRepository) Create(b *models.Block) error { return r.DB.Create(b).Error }

func (r *BlockRepository) Update(b *models.Block) error { return r.DB.Save(b).Error }

func (r *BlockRepository) Delete(id uint) error { return r.DB.Delete(&models.Block{}, id).Error }

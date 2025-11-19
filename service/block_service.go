package service

import (
	"yards/models"
	"yards/repository"
	"errors"
)

type BlockServiceCRUD struct {
	Repo *repository.BlockRepository
}

func NewBlockServiceCRUD(r *repository.BlockRepository) *BlockServiceCRUD { return &BlockServiceCRUD{Repo: r} }

func (s *BlockServiceCRUD) List(offset, limit int) ([]models.Block, int64, error) {
	return s.Repo.List(offset, limit)
}

func (s *BlockServiceCRUD) ListByYard(yardID uint) ([]models.Block, error) {
	return s.Repo.ListByYard(yardID)
}

func (s *BlockServiceCRUD) Get(id uint) (*models.Block, error) {
	return s.Repo.GetByID(id)
}

func (s *BlockServiceCRUD) Create(b *models.Block) error {
	if b.Code == "" {
		return errors.New("code required")
	}
	if b.Slots <= 0 || b.Rows <= 0 || b.Tiers <= 0 {
		return errors.New("capacity fields must be > 0")
	}
	return s.Repo.Create(b)
}

func (s *BlockServiceCRUD) Update(id uint, payload *models.Block) (*models.Block, error) {
	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	existing.Code = payload.Code
	existing.Slots = payload.Slots
	existing.Rows = payload.Rows
	existing.Tiers = payload.Tiers
	existing.YardID = payload.YardID
	if err := s.Repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *BlockServiceCRUD) Delete(id uint) error {
	return s.Repo.Delete(id)
}

package service

import (
	"yards/models"
	"yards/repository"
	"errors"
)

type YardPlanServiceCRUD struct {
	Repo *repository.PlanRepository
}

func NewYardPlanServiceCRUD(r *repository.PlanRepository) *YardPlanServiceCRUD { return &YardPlanServiceCRUD{Repo: r} }

func (s *YardPlanServiceCRUD) List(offset, limit int) ([]models.YardPlan, int64, error) {
	return s.Repo.List(offset, limit)
}

func (s *YardPlanServiceCRUD) Get(id uint) (*models.YardPlan, error) {
	return s.Repo.GetByID(id)
}

func (s *YardPlanServiceCRUD) Create(p *models.YardPlan) error {
	if p.BlockID == 0 || p.SlotFrom <= 0 || p.RowFrom <= 0 {
		return errors.New("block_id, slot_from and row_from required")
	}
	return s.Repo.Create(p)
}

func (s *YardPlanServiceCRUD) Update(id uint, payload *models.YardPlan) (*models.YardPlan, error) {
	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	existing.BlockID = payload.BlockID
	existing.SlotFrom = payload.SlotFrom
	existing.SlotTo = payload.SlotTo
	existing.RowFrom = payload.RowFrom
	existing.RowTo = payload.RowTo
	existing.Size = payload.Size
	existing.Height = payload.Height
	existing.Type = payload.Type
	if err := s.Repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *YardPlanServiceCRUD) Delete(id uint) error {
	return s.Repo.Delete(id)
}

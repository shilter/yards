package service

import (
	"yards/models"
	"yards/repository"
	"errors"
)

type YardServiceCRUD struct {
	Repo *repository.YardRepository
}

func NewYardServiceCRUD(r *repository.YardRepository) *YardServiceCRUD { return &YardServiceCRUD{Repo: r} }

func (s *YardServiceCRUD) List(offset, limit int) ([]models.Yard, int64, error) {
	return s.Repo.List(offset, limit)
}

func (s *YardServiceCRUD) Get(id uint) (*models.Yard, error) {
	return s.Repo.GetByID(id)
}

func (s *YardServiceCRUD) Create(y *models.Yard) error {
	if y.Code == "" {
		return errors.New("code required")
	}
	return s.Repo.Create(y)
}

func (s *YardServiceCRUD) Update(id uint, payload *models.Yard) (*models.Yard, error) {
	existing, err := s.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	existing.Code = payload.Code
	existing.Name = payload.Name
	if err := s.Repo.Update(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *YardServiceCRUD) Delete(id uint) error {
	return s.Repo.Delete(id)
}

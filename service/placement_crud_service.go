package service

import (
	"errors"
	"yards/database"
	"yards/models"
)

type PlacementCrudService struct {}

func NewPlacementCrudService() *PlacementCrudService {
	return &PlacementCrudService{}
}

func (s *PlacementCrudService) List() ([]models.Placement, error) {
	var data []models.Placement
	err := database.Database.Find(&data).Error
	return data, err
}

func (s *PlacementCrudService) Get(id string) (*models.Placement, error) {
	var data models.Placement
	err := database.Database.First(&data, id).Error
	if err != nil {
		return nil, errors.New("placement not found")
	}
	return &data, nil
}

func (s *PlacementCrudService) Delete(id string) error {
	return database.Database.Delete(&models.Placement{}, id).Error
}

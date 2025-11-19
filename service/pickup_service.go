package service

import (
	"errors"
	"time"
	"gorm.io/gorm"
	"yards/repository"
)

type PickupService struct {
	YardRepo      *repository.YardRepository
	PlacementRepo *repository.PlacementRepository
	DB            *gorm.DB
}

type PickupInput struct {
	Yard            string
	ContainerNumber string
}

func NewPickupService(
	db *gorm.DB,
	yardRepo *repository.YardRepository,
	placementRepo *repository.PlacementRepository,
) *PickupService {
	return &PickupService{
		DB:            db,
		YardRepo:      yardRepo,
		PlacementRepo: placementRepo,
	}
}

func (s *PickupService) Pickup(input PickupInput) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		yard, err := s.YardRepo.GetByCode(input.Yard)
		if err != nil {
			return errors.New("yard not found")
		}

		placement, err := s.PlacementRepo.GetActiveByContainer(yard.ID, input.ContainerNumber)
		if err != nil {
			return errors.New("container not found or already picked up")
		}

		now := time.Now()
		return s.PlacementRepo.UpdatePickup(placement.ID, &now)
	})
}

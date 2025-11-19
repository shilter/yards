package service

import (
	"errors"
	"time"
	"gorm.io/gorm"
	"yards/models"
	"yards/repository"
)

type PlacementService struct {
	YardRepo      *repository.YardRepository
	BlockRepo     *repository.BlockRepository
	PlanRepo      *repository.PlanRepository
	PlacementRepo *repository.PlacementRepository
	DB            *gorm.DB
}

type PlacementInput struct {
	Yard            string
	Block           string
	Slot            int
	Row             int
	Tier            int
	ContainerNumber string
	Size            int
	Height          float32
	Type            string
}

func NewPlacementService(
	db *gorm.DB,
	yardRepo *repository.YardRepository,
	blockRepo *repository.BlockRepository,
	planRepo *repository.PlanRepository,
	placementRepo *repository.PlacementRepository,
) *PlacementService {
	return &PlacementService{
		DB:            db,
		YardRepo:      yardRepo,
		BlockRepo:     blockRepo,
		PlanRepo:      planRepo,
		PlacementRepo: placementRepo,
	}
}

func (s *PlacementService) Place(input PlacementInput) error {

	return s.DB.Transaction(func(tx *gorm.DB) error {

		yard, err := s.YardRepo.GetByCode(input.Yard)
		if err != nil {
			return errors.New("yard not found")
		}

		block, err := s.BlockRepo.GetByCode(yard.ID, input.Block)
		if err != nil {
			return errors.New("block not found")
		}

		if input.Slot < 1 || input.Slot > block.Slots {
			return errors.New("slot out of range")
		}
		if input.Row < 1 || input.Row > block.Rows {
			return errors.New("row out of range")
		}
		if input.Tier < 1 || input.Tier > block.Tiers {
			return errors.New("tier out of range")
		}

		if input.Size == 40 && (input.Slot+1) > block.Slots {
			return errors.New("not enough slot for 40ft")
		}

		occ, _ := s.PlacementRepo.CountOccupied(block.ID, input.Slot, input.Row, input.Tier)
		if occ > 0 {
			return errors.New("position occupied")
		}

		if input.Size == 40 {
			occ2, _ := s.PlacementRepo.CountOccupied(block.ID, input.Slot+1, input.Row, input.Tier)
			if occ2 > 0 {
				return errors.New("position occupied (40ft)")
			}
		}

		plan1, _ := s.PlanRepo.CountOverlap(block.ID, input.Slot, input.Row)
		if plan1 > 0 {
			return errors.New("reserved by yard plan")
		}

		if input.Size == 40 {
			plan2, _ := s.PlanRepo.CountOverlap(block.ID, input.Slot+1, input.Row)
			if plan2 > 0 {
				return errors.New("reserved by yard plan (40ft)")
			}
		}

		placement := models.Placement{
			YardID:          yard.ID,
			BlockID:         block.ID,
			ContainerNumber: input.ContainerNumber,
			Slot:            input.Slot,
			Row:             input.Row,
			Tier:            input.Tier,
			Size:            input.Size,
			Height:          input.Height,
			Type:            input.Type,
			PlacedAt:        time.Now(),
		}

		return s.PlacementRepo.Create(&placement)
	})
}

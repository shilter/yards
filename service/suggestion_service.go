package service

import (
	"errors"
	"yards/repository"
)

type SuggestionService struct {
	YardRepo      *repository.YardRepository
	PlanRepo      *repository.PlanRepository
	PlacementRepo *repository.PlacementRepository
}

type SuggestionRequest struct {
	Yard            string  `json:"yard" binding:"required"`
	ContainerNumber string  `json:"container_number" binding:"required"`
	ContainerSize   int     `json:"container_size" binding:"required"`
	ContainerHeight float64 `json:"container_height" binding:"required"`
	ContainerType   string  `json:"container_type" binding:"required"`
}

type SuggestionOutput struct {
	Block string `json:"block"`
	Slot  int    `json:"slot"`
	Row   int    `json:"row"`
	Tier  int    `json:"tier"`
}

func NewSuggestionService(
	yardRepo *repository.YardRepository,
	planRepo *repository.PlanRepository,
	placementRepo *repository.PlacementRepository,
) *SuggestionService {
	return &SuggestionService{
		YardRepo:      yardRepo,
		PlanRepo:      planRepo,
		PlacementRepo: placementRepo,
	}
}

func (s *SuggestionService) Suggest(input SuggestionRequest) (*SuggestionOutput, error) {

	yard, err := s.YardRepo.GetByCode(input.Yard)
	if err != nil {
		return nil, errors.New("yard not found")
	}

	for _, block := range yard.Blocks {

		maxSlot := block.Slots
		if input.ContainerSize == 40 {
			maxSlot = block.Slots - 1
		}

		for slot := 1; slot <= maxSlot; slot++ {
			for row := 1; row <= block.Rows; row++ {
				for tier := 1; tier <= block.Tiers; tier++ {

					occupied, _ := s.PlacementRepo.CountOccupied(block.ID, slot, row, tier)
					if occupied > 0 {
						continue
					}

					if input.ContainerSize == 40 {
						occup2, _ := s.PlacementRepo.CountOccupied(block.ID, slot+1, row, tier)
						if occup2 > 0 {
							continue
						}
					}

					planCount, _ := s.PlanRepo.CountOverlap(block.ID, slot, row)
					if planCount > 0 {
						continue
					}

					if input.ContainerSize == 40 {
						plan2, _ := s.PlanRepo.CountOverlap(block.ID, slot+1, row)
						if plan2 > 0 {
							continue
						}
					}

					return &SuggestionOutput{
						Block: block.Code,
						Slot:  slot,
						Row:   row,
						Tier:  tier,
					}, nil
				}
			}
		}
	}

	return nil, errors.New("no available position found")
}

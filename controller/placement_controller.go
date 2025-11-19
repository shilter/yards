package controller

import (
	"net/http"
	"yards/service"
	"github.com/gin-gonic/gin"
)

type PlacementController struct {
	PlacementService *service.PlacementService
}

func NewPlacementController(service *service.PlacementService) *PlacementController {
	return &PlacementController{PlacementService: service}
}

func (c *PlacementController) Place(ctx *gin.Context) {

	var input service.PlacementInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err := c.PlacementService.Place(input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Container placed successfully",
	})
}

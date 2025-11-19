package controller

import (
	"net/http"
	"yards/service"

	"github.com/gin-gonic/gin"
)

type PickupController struct {
	PickupService *service.PickupService
}

func NewPickupController(s *service.PickupService) *PickupController {
	return &PickupController{PickupService: s}
}

func (c *PickupController) Pickup(ctx *gin.Context) {

	var input service.PickupInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err := c.PickupService.Pickup(input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Container picked up",
	})
}

package controller

import (
	"net/http"
	"yards/service"
	"github.com/gin-gonic/gin"
)

type PlacementCrudController struct {
	Service *service.PlacementCrudService
}

func NewPlacementCrudController(s *service.PlacementCrudService) *PlacementCrudController {
	return &PlacementCrudController{Service: s}
}

func (c *PlacementCrudController) List(ctx *gin.Context) {
	data, err := c.Service.List()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "success",
		"data":    data,
	})
}

func (c *PlacementCrudController) Get(ctx *gin.Context) {
	id := ctx.Param("id")

	data, err := c.Service.Get(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "success",
		"data":    data,
	})
}

func (c *PlacementCrudController) Delete(ctx *gin.Context) {
	id := ctx.Param("id")

	err := c.Service.Delete(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "deleted",
	})
}

package controller

import (
	"net/http"
	"yards/service"
	"github.com/gin-gonic/gin"
)

type SuggestionController struct {
	Service *service.SuggestionService
}

func NewSuggestionController(s *service.SuggestionService) *SuggestionController {
	return &SuggestionController{Service: s}
}

func (c *SuggestionController) Suggestion(ctx *gin.Context) {
	var req service.SuggestionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	data, err := c.Service.Suggest(req)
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

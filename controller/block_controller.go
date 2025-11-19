package controller

import (
	"net/http"
	"strconv"
	"yards/models"
	"yards/service"
	"github.com/gin-gonic/gin"
)

type BlockController struct {
	Service *service.BlockServiceCRUD
}

func NewBlockController(s *service.BlockServiceCRUD) *BlockController { return &BlockController{Service: s} }

func (ctl *BlockController) List(c *gin.Context) {
	page := 1
	limit := 50
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil { page = v }
	}
	offset := (page - 1) * limit
	list, total, err := ctl.Service.List(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "ok", "data": gin.H{"total": total, "blocks": list}})
}

func (ctl *BlockController) ListByYard(c *gin.Context) {
	yardID64, _ := strconv.ParseUint(c.Param("yard_id"), 10, 64)
	yardID := uint(yardID64)
	list, err := ctl.Service.ListByYard(yardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "ok", "data": list})
}

func (ctl *BlockController) Get(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	b, err := ctl.Service.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "ok", "data": b})
}

func (ctl *BlockController) Create(c *gin.Context) {
	var payload models.Block
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := ctl.Service.Create(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "created", "data": payload})
}

func (ctl *BlockController) Update(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	var payload models.Block
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	updated, err := ctl.Service.Update(id, &payload)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "updated", "data": updated})
}

func (ctl *BlockController) Delete(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	if err := ctl.Service.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "deleted"})
}

package controller

import (
	"net/http"
	"strconv"
	"yards/models"
	"yards/service"
	"github.com/gin-gonic/gin"
)

type YardPlanController struct {
	Service *service.YardPlanServiceCRUD
}

func NewYardPlanController(s *service.YardPlanServiceCRUD) *YardPlanController { return &YardPlanController{Service: s} }

func (ctl *YardPlanController) List(c *gin.Context) {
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
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "ok", "data": gin.H{"total": total, "plans": list}})
}

func (ctl *YardPlanController) Get(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	p, err := ctl.Service.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "ok", "data": p})
}

func (ctl *YardPlanController) Create(c *gin.Context) {
	var payload models.YardPlan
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

func (ctl *YardPlanController) Update(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	var payload models.YardPlan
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

func (ctl *YardPlanController) Delete(c *gin.Context) {
	id64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	id := uint(id64)
	if err := ctl.Service.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "deleted"})
}

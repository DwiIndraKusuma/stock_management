package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/services"
)

type StockInHandler struct {
	service *services.StockInService
}

func NewStockInHandler(service *services.StockInService) *StockInHandler {
	return &StockInHandler{service: service}
}

func (h *StockInHandler) List(c *gin.Context) {
	stockIns, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  stockIns,
		"count": len(stockIns),
	})
}

func (h *StockInHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	stockIn, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "stock in transaction not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stockIn,
	})
}

func (h *StockInHandler) Create(c *gin.Context) {
	var stockIn models.StockIn
	if err := c.ShouldBindJSON(&stockIn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := h.service.Create(&stockIn); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    stockIn,
		"message": "stock in transaction created successfully",
	})
}

func (h *StockInHandler) UpdateStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	status := models.StockInStatus(req.Status)
	if err := h.service.UpdateStatus(uint(id), status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "status updated successfully",
	})
}

func (h *StockInHandler) Cancel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	if err := h.service.Cancel(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "stock in transaction cancelled successfully",
	})
}

package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/services"
)

type StockOutHandler struct {
	service *services.StockOutService
}

func NewStockOutHandler(service *services.StockOutService) *StockOutHandler {
	return &StockOutHandler{service: service}
}

func (h *StockOutHandler) List(c *gin.Context) {
	stockOuts, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  stockOuts,
		"count": len(stockOuts),
	})
}

func (h *StockOutHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	stockOut, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "stock out transaction not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": stockOut,
	})
}

func (h *StockOutHandler) Create(c *gin.Context) {
	var stockOut models.StockOut
	if err := c.ShouldBindJSON(&stockOut); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := h.service.Create(&stockOut); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    stockOut,
		"message": "stock out transaction created (DRAFT allocation) successfully",
	})
}

func (h *StockOutHandler) UpdateStatus(c *gin.Context) {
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

	status := models.StockOutStatus(req.Status)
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

func (h *StockOutHandler) Cancel(c *gin.Context) {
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
		"message": "stock out transaction cancelled successfully",
	})
}

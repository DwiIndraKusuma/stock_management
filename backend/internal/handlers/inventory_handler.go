package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/services"
)

type InventoryHandler struct {
	service *services.InventoryService
}

func NewInventoryHandler(service *services.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func (h *InventoryHandler) List(c *gin.Context) {
	name := c.Query("name")
	sku := c.Query("sku")
	customerIDStr := c.Query("customer_id")

	var customerID uint
	if customerIDStr != "" {
		id, err := strconv.ParseUint(customerIDStr, 10, 32)
		if err == nil {
			customerID = uint(id)
		}
	}

	inventories, err := h.service.GetAll(name, sku, customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  inventories,
		"count": len(inventories),
	})
}

func (h *InventoryHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	inventory, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "inventory not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": inventory,
	})
}

func (h *InventoryHandler) Create(c *gin.Context) {
	var inventory struct {
		SKU            string `json:"sku" binding:"required"`
		Name           string `json:"name" binding:"required"`
		CustomerID     uint   `json:"customer_id" binding:"required"`
		PhysicalStock  int    `json:"physical_stock"`
		AvailableStock int    `json:"available_stock"`
	}

	if err := c.ShouldBindJSON(&inventory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	inv := &models.Inventory{
		SKU:            inventory.SKU,
		Name:           inventory.Name,
		CustomerID:     inventory.CustomerID,
		PhysicalStock:  inventory.PhysicalStock,
		AvailableStock: inventory.AvailableStock,
	}

	if err := h.service.Create(inv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    inv,
		"message": "inventory created successfully",
	})
}

func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return
	}

	var req struct {
		Stock int `json:"stock" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := h.service.AdjustStock(uint(id), req.Stock); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "stock adjusted successfully",
	})
}

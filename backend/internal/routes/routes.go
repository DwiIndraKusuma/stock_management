package routes

import (
	"github.com/gin-gonic/gin"
	"smart-inventory-backend/internal/handlers"
	"smart-inventory-backend/pkg/middleware"
)

func SetupRoutes(h *handlers.Handlers) *gin.Engine {
	router := gin.Default()

	// Global middleware
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Inventory routes
		inventory := api.Group("/inventory")
		{
			inventory.GET("", h.Inventory.List)
			inventory.POST("", h.Inventory.Create)
			inventory.GET("/:id", h.Inventory.GetByID)
			inventory.PUT("/:id/adjust", h.Inventory.AdjustStock)
		}

		// Stock In routes
		stockIn := api.Group("/stock-in")
		{
			stockIn.GET("", h.StockIn.List)
			stockIn.POST("", h.StockIn.Create)
			stockIn.GET("/:id", h.StockIn.GetByID)
			stockIn.PUT("/:id/status", h.StockIn.UpdateStatus)
			stockIn.DELETE("/:id", h.StockIn.Cancel)
		}

		// Stock Out routes
		stockOut := api.Group("/stock-out")
		{
			stockOut.GET("", h.StockOut.List)
			stockOut.POST("", h.StockOut.Create)
			stockOut.GET("/:id", h.StockOut.GetByID)
			stockOut.PUT("/:id/status", h.StockOut.UpdateStatus)
			stockOut.DELETE("/:id", h.StockOut.Cancel)
		}

		// Report routes
		reports := api.Group("/reports")
		{
			reports.GET("/stock-in", h.Report.GetStockInReport)
			reports.GET("/stock-out", h.Report.GetStockOutReport)
		}
	}

	return router
}

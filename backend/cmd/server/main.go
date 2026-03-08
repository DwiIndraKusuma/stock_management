package main

import (
	"fmt"
	"log"

	"smart-inventory-backend/internal/config"
	"smart-inventory-backend/internal/database"
	"smart-inventory-backend/internal/handlers"
	"smart-inventory-backend/internal/repositories"
	"smart-inventory-backend/internal/routes"
	"smart-inventory-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Connect to database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize repositories
	inventoryRepo := repositories.NewInventoryRepository(db)
	stockInRepo := repositories.NewStockInRepository(db)
	stockOutRepo := repositories.NewStockOutRepository(db)
	logRepo := repositories.NewTransactionLogRepository(db)
	// customerRepo := repositories.NewCustomerRepository(db) // Reserved for future use

	// Initialize services
	inventoryService := services.NewInventoryService(inventoryRepo, logRepo, db)
	stockInService := services.NewStockInService(stockInRepo, inventoryRepo, logRepo, db)
	stockOutService := services.NewStockOutService(stockOutRepo, inventoryRepo, logRepo, db)
	reportService := services.NewReportService(stockInRepo, stockOutRepo)

	// Initialize handlers
	handlers := handlers.NewHandlers(
		inventoryService,
		stockInService,
		stockOutService,
		reportService,
	)

	// Setup routes
	router := routes.SetupRoutes(handlers)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

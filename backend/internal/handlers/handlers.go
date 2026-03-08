package handlers

import (
	"smart-inventory-backend/internal/services"
)

type Handlers struct {
	Inventory *InventoryHandler
	StockIn   *StockInHandler
	StockOut  *StockOutHandler
	Report    *ReportHandler
}

func NewHandlers(
	inventoryService *services.InventoryService,
	stockInService *services.StockInService,
	stockOutService *services.StockOutService,
	reportService *services.ReportService,
) *Handlers {
	return &Handlers{
		Inventory: NewInventoryHandler(inventoryService),
		StockIn:   NewStockInHandler(stockInService),
		StockOut:  NewStockOutHandler(stockOutService),
		Report:    NewReportHandler(reportService),
	}
}

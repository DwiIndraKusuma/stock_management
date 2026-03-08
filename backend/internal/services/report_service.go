package services

import (
	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/repositories"
)

type ReportService struct {
	stockInRepo  *repositories.StockInRepository
	stockOutRepo *repositories.StockOutRepository
}

func NewReportService(
	stockInRepo *repositories.StockInRepository,
	stockOutRepo *repositories.StockOutRepository,
) *ReportService {
	return &ReportService{
		stockInRepo:  stockInRepo,
		stockOutRepo: stockOutRepo,
	}
}

func (s *ReportService) GetStockInReport() ([]models.StockIn, error) {
	// Only return DONE transactions
	return s.stockInRepo.GetDoneTransactions()
}

func (s *ReportService) GetStockOutReport() ([]models.StockOut, error) {
	// Only return DONE transactions
	return s.stockOutRepo.GetDoneTransactions()
}

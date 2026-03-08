package services

import (
	"errors"

	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/repositories"

	"gorm.io/gorm"
)

type StockInService struct {
	stockInRepo   *repositories.StockInRepository
	inventoryRepo *repositories.InventoryRepository
	logRepo       *repositories.TransactionLogRepository
	db            *gorm.DB
}

func NewStockInService(
	stockInRepo *repositories.StockInRepository,
	inventoryRepo *repositories.InventoryRepository,
	logRepo *repositories.TransactionLogRepository,
	db *gorm.DB,
) *StockInService {
	return &StockInService{
		stockInRepo:   stockInRepo,
		inventoryRepo: inventoryRepo,
		logRepo:       logRepo,
		db:            db,
	}
}

func (s *StockInService) Create(stockIn *models.StockIn) error {
	if stockIn.InventoryID == 0 {
		return errors.New("inventory_id is required")
	}
	if stockIn.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	// Verify inventory exists
	_, err := s.inventoryRepo.GetByID(stockIn.InventoryID)
	if err != nil {
		return errors.New("inventory not found")
	}

	stockIn.Status = models.StockInStatusCreated
	if err := s.stockInRepo.Create(stockIn); err != nil {
		return err
	}

	// Log transaction
	log := &models.TransactionLog{
		TransactionType: models.TransactionTypeStockIn,
		TransactionID:   stockIn.ID,
		InventoryID:    stockIn.InventoryID,
		OldStatus:      "",
		NewStatus:      string(models.StockInStatusCreated),
		Quantity:       stockIn.Quantity,
	}
	return s.logRepo.Create(log)
}

func (s *StockInService) UpdateStatus(id uint, newStatus models.StockInStatus) error {
	stockIn, err := s.stockInRepo.GetByID(id)
	if err != nil {
		return errors.New("stock in transaction not found")
	}

	oldStatus := stockIn.Status

	// Validate status transition
	if !s.isValidStatusTransition(oldStatus, newStatus) {
		return errors.New("invalid status transition")
	}

	// Use transaction to ensure atomicity
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Update status
		if err := tx.Model(&models.StockIn{}).
			Where("id = ?", id).
			Update("status", newStatus).Error; err != nil {
			return err
		}

		// If status becomes DONE, increase physical stock
		if newStatus == models.StockInStatusDone && oldStatus != models.StockInStatusDone {
			if err := tx.Model(&models.Inventory{}).
				Where("id = ?", stockIn.InventoryID).
				Update("physical_stock", gorm.Expr("physical_stock + ?", stockIn.Quantity)).Error; err != nil {
				return err
			}

			// Recalculate available stock
			availableStock, err := s.calculateAvailableStockInTx(tx, stockIn.InventoryID)
			if err != nil {
				return err
			}
			if err := tx.Model(&models.Inventory{}).
				Where("id = ?", stockIn.InventoryID).
				Update("available_stock", availableStock).Error; err != nil {
				return err
			}
		}

		// Log transaction
		log := &models.TransactionLog{
			TransactionType: models.TransactionTypeStockIn,
			TransactionID:   id,
			InventoryID:    stockIn.InventoryID,
			OldStatus:      string(oldStatus),
			NewStatus:      string(newStatus),
			Quantity:       stockIn.Quantity,
		}
		return tx.Create(log).Error
	})
}

func (s *StockInService) Cancel(id uint) error {
	stockIn, err := s.stockInRepo.GetByID(id)
	if err != nil {
		return errors.New("stock in transaction not found")
	}

	// Only allow cancellation if status is not DONE
	if stockIn.Status == models.StockInStatusDone {
		return errors.New("cannot cancel stock in transaction with DONE status")
	}

	return s.UpdateStatus(id, models.StockInStatusCancelled)
}

func (s *StockInService) GetAll() ([]models.StockIn, error) {
	return s.stockInRepo.GetAll()
}

func (s *StockInService) GetByID(id uint) (*models.StockIn, error) {
	return s.stockInRepo.GetByID(id)
}

func (s *StockInService) isValidStatusTransition(oldStatus, newStatus models.StockInStatus) bool {
	validTransitions := map[models.StockInStatus][]models.StockInStatus{
		models.StockInStatusCreated:     {models.StockInStatusInProgress, models.StockInStatusCancelled},
		models.StockInStatusInProgress:  {models.StockInStatusDone, models.StockInStatusCancelled},
		models.StockInStatusDone:       {}, // No transitions from DONE
		models.StockInStatusCancelled:   {}, // No transitions from CANCELLED
	}

	allowed, exists := validTransitions[oldStatus]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == newStatus {
			return true
		}
	}

	return false
}

func (s *StockInService) calculateAvailableStockInTx(tx *gorm.DB, id uint) (int, error) {
	var inventory models.Inventory
	if err := tx.First(&inventory, id).Error; err != nil {
		return 0, err
	}

	var reservedStock int
	err := tx.Model(&models.StockOut{}).
		Where("inventory_id = ? AND status IN ?", id, []string{"DRAFT", "IN_PROGRESS"}).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&reservedStock).Error

	if err != nil {
		return 0, err
	}

	return inventory.PhysicalStock - reservedStock, nil
}

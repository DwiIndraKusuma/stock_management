package services

import (
	"errors"

	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/repositories"

	"gorm.io/gorm"
)

type StockOutService struct {
	stockOutRepo  *repositories.StockOutRepository
	inventoryRepo *repositories.InventoryRepository
	logRepo       *repositories.TransactionLogRepository
	db            *gorm.DB
}

func NewStockOutService(
	stockOutRepo *repositories.StockOutRepository,
	inventoryRepo *repositories.InventoryRepository,
	logRepo *repositories.TransactionLogRepository,
	db *gorm.DB,
) *StockOutService {
	return &StockOutService{
		stockOutRepo:  stockOutRepo,
		inventoryRepo: inventoryRepo,
		logRepo:       logRepo,
		db:            db,
	}
}

// Create (Phase 1: Allocation) - Creates DRAFT reservation
func (s *StockOutService) Create(stockOut *models.StockOut) error {
	if stockOut.InventoryID == 0 {
		return errors.New("inventory_id is required")
	}
	if stockOut.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	// Verify inventory exists and check available stock
	_, err := s.inventoryRepo.GetByID(stockOut.InventoryID)
	if err != nil {
		return errors.New("inventory not found")
	}

	// Calculate available stock
	availableStock, err := s.inventoryRepo.CalculateAvailableStock(stockOut.InventoryID)
	if err != nil {
		return err
	}

	if availableStock < stockOut.Quantity {
		return errors.New("insufficient available stock")
	}

	// Use transaction for two-phase commitment
	return s.db.Transaction(func(tx *gorm.DB) error {
		stockOut.Status = models.StockOutStatusDraft
		if err := tx.Create(stockOut).Error; err != nil {
			return err
		}

		// Update available stock (reserve it)
		availableStock, err := s.calculateAvailableStockInTx(tx, stockOut.InventoryID)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.Inventory{}).
			Where("id = ?", stockOut.InventoryID).
			Update("available_stock", availableStock).Error; err != nil {
			return err
		}

		// Log transaction
		log := &models.TransactionLog{
			TransactionType: models.TransactionTypeStockOut,
			TransactionID:   stockOut.ID,
			InventoryID:    stockOut.InventoryID,
			OldStatus:      "",
			NewStatus:      string(models.StockOutStatusDraft),
			Quantity:       stockOut.Quantity,
		}
		return tx.Create(log).Error
	})
}

// UpdateStatus (Phase 2: Execution) - Updates status and handles stock
func (s *StockOutService) UpdateStatus(id uint, newStatus models.StockOutStatus) error {
	stockOut, err := s.stockOutRepo.GetByID(id)
	if err != nil {
		return errors.New("stock out transaction not found")
	}

	oldStatus := stockOut.Status

	// Validate status transition
	if !s.isValidStatusTransition(oldStatus, newStatus) {
		return errors.New("invalid status transition")
	}

	// Use transaction to ensure atomicity
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Update status
		if err := tx.Model(&models.StockOut{}).
			Where("id = ?", id).
			Update("status", newStatus).Error; err != nil {
			return err
		}

		// If status becomes DONE, reduce physical stock
		if newStatus == models.StockOutStatusDone && oldStatus != models.StockOutStatusDone {
			if err := tx.Model(&models.Inventory{}).
				Where("id = ?", stockOut.InventoryID).
				Update("physical_stock", gorm.Expr("physical_stock - ?", stockOut.Quantity)).Error; err != nil {
				return err
			}
		}

		// If cancelled from IN_PROGRESS, restore available stock (rollback)
		if newStatus == models.StockOutStatusCancelled && oldStatus == models.StockOutStatusInProgress {
			// Recalculate available stock (will include the cancelled reservation)
			availableStock, err := s.calculateAvailableStockInTx(tx, stockOut.InventoryID)
			if err != nil {
				return err
			}
			if err := tx.Model(&models.Inventory{}).
				Where("id = ?", stockOut.InventoryID).
				Update("available_stock", availableStock).Error; err != nil {
				return err
			}
		}

		// If moving from DRAFT to IN_PROGRESS, update available stock
		if newStatus == models.StockOutStatusInProgress && oldStatus == models.StockOutStatusDraft {
			availableStock, err := s.calculateAvailableStockInTx(tx, stockOut.InventoryID)
			if err != nil {
				return err
			}
			if err := tx.Model(&models.Inventory{}).
				Where("id = ?", stockOut.InventoryID).
				Update("available_stock", availableStock).Error; err != nil {
				return err
			}
		}

		// Log transaction
		log := &models.TransactionLog{
			TransactionType: models.TransactionTypeStockOut,
			TransactionID:   id,
			InventoryID:    stockOut.InventoryID,
			OldStatus:      string(oldStatus),
			NewStatus:      string(newStatus),
			Quantity:       stockOut.Quantity,
		}
		return tx.Create(log).Error
	})
}

func (s *StockOutService) Cancel(id uint) error {
	stockOut, err := s.stockOutRepo.GetByID(id)
	if err != nil {
		return errors.New("stock out transaction not found")
	}

	// Allow cancellation from DRAFT or IN_PROGRESS
	if stockOut.Status == models.StockOutStatusDone {
		return errors.New("cannot cancel stock out transaction with DONE status")
	}

	return s.UpdateStatus(id, models.StockOutStatusCancelled)
}

func (s *StockOutService) GetAll() ([]models.StockOut, error) {
	return s.stockOutRepo.GetAll()
}

func (s *StockOutService) GetByID(id uint) (*models.StockOut, error) {
	return s.stockOutRepo.GetByID(id)
}

func (s *StockOutService) isValidStatusTransition(oldStatus, newStatus models.StockOutStatus) bool {
	validTransitions := map[models.StockOutStatus][]models.StockOutStatus{
		models.StockOutStatusDraft:      {models.StockOutStatusInProgress, models.StockOutStatusCancelled},
		models.StockOutStatusInProgress: {models.StockOutStatusDone, models.StockOutStatusCancelled},
		models.StockOutStatusDone:       {}, // No transitions from DONE
		models.StockOutStatusCancelled:   {}, // No transitions from CANCELLED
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

func (s *StockOutService) calculateAvailableStockInTx(tx *gorm.DB, id uint) (int, error) {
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

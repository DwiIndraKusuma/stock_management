package services

import (
	"errors"

	"smart-inventory-backend/internal/models"
	"smart-inventory-backend/internal/repositories"

	"gorm.io/gorm"
)

type InventoryService struct {
	inventoryRepo *repositories.InventoryRepository
	logRepo       *repositories.TransactionLogRepository
	db            *gorm.DB
}

func NewInventoryService(
	inventoryRepo *repositories.InventoryRepository,
	logRepo *repositories.TransactionLogRepository,
	db *gorm.DB,
) *InventoryService {
	return &InventoryService{
		inventoryRepo: inventoryRepo,
		logRepo:       logRepo,
		db:            db,
	}
}

func (s *InventoryService) GetAll(name, sku string, customerID uint) ([]models.Inventory, error) {
	inventories, err := s.inventoryRepo.GetAll(name, sku, customerID)
	if err != nil {
		return nil, err
	}

	// Calculate available stock for each inventory
	for i := range inventories {
		availableStock, err := s.inventoryRepo.CalculateAvailableStock(inventories[i].ID)
		if err != nil {
			continue
		}
		inventories[i].AvailableStock = availableStock
	}

	return inventories, nil
}

func (s *InventoryService) GetByID(id uint) (*models.Inventory, error) {
	inventory, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Calculate available stock
	availableStock, err := s.inventoryRepo.CalculateAvailableStock(id)
	if err != nil {
		return nil, err
	}
	inventory.AvailableStock = availableStock

	return inventory, nil
}

func (s *InventoryService) AdjustStock(id uint, newStock int) error {
	if newStock < 0 {
		return errors.New("stock cannot be negative")
	}

	inventory, err := s.inventoryRepo.GetByID(id)
	if err != nil {
		return err
	}

	oldStock := inventory.PhysicalStock
	quantityChange := newStock - oldStock

	// Use transaction to ensure atomicity
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Update physical stock
		if err := tx.Model(&models.Inventory{}).
			Where("id = ?", id).
			Update("physical_stock", newStock).Error; err != nil {
			return err
		}

		// Recalculate available stock using transaction
		availableStock, err := s.calculateAvailableStockInTx(tx, id)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.Inventory{}).
			Where("id = ?", id).
			Update("available_stock", availableStock).Error; err != nil {
			return err
		}

		// Log transaction
		log := &models.TransactionLog{
			TransactionType: models.TransactionTypeStockIn,
			TransactionID:   0, // Manual adjustment
			InventoryID:     id,
			OldStatus:       "ADJUSTMENT",
			NewStatus:       "ADJUSTED",
			Quantity:        quantityChange,
		}
		if err := s.logRepo.Create(log); err != nil {
			return err
		}

		return nil
	})
}

func (s *InventoryService) Create(inventory *models.Inventory) error {
	if inventory.SKU == "" {
		return errors.New("SKU is required")
	}
	if inventory.Name == "" {
		return errors.New("name is required")
	}
	if inventory.CustomerID == 0 {
		return errors.New("customer_id is required")
	}

	return s.inventoryRepo.Create(inventory)
}

func (s *InventoryService) calculateAvailableStockInTx(tx *gorm.DB, id uint) (int, error) {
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

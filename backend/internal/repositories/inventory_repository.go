package repositories

import (
	"smart-inventory-backend/internal/models"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) GetAll(name, sku string, customerID uint) ([]models.Inventory, error) {
	var inventories []models.Inventory
	query := r.db.Preload("Customer")

	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}
	if sku != "" {
		query = query.Where("sku ILIKE ?", "%"+sku+"%")
	}
	if customerID > 0 {
		query = query.Where("customer_id = ?", customerID)
	}

	err := query.Find(&inventories).Error
	return inventories, err
}

func (r *InventoryRepository) GetByID(id uint) (*models.Inventory, error) {
	var inventory models.Inventory
	err := r.db.Preload("Customer").First(&inventory, id).Error
	if err != nil {
		return nil, err
	}
	return &inventory, nil
}

func (r *InventoryRepository) Create(inventory *models.Inventory) error {
	return r.db.Create(inventory).Error
}

func (r *InventoryRepository) Update(inventory *models.Inventory) error {
	return r.db.Save(inventory).Error
}

func (r *InventoryRepository) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&models.Inventory{}).
		Where("id = ?", id).
		Update("physical_stock", gorm.Expr("physical_stock + ?", quantity)).Error
}

func (r *InventoryRepository) AdjustStock(id uint, newStock int) error {
	return r.db.Model(&models.Inventory{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"physical_stock": newStock,
		}).Error
}

func (r *InventoryRepository) UpdateAvailableStock(id uint, quantity int) error {
	return r.db.Model(&models.Inventory{}).
		Where("id = ?", id).
		Update("available_stock", gorm.Expr("available_stock + ?", quantity)).Error
}

func (r *InventoryRepository) CalculateAvailableStock(id uint) (int, error) {
	var inventory models.Inventory
	if err := r.db.First(&inventory, id).Error; err != nil {
		return 0, err
	}

	// Get sum of DRAFT and IN_PROGRESS stock_out quantities
	var reservedStock int
	err := r.db.Model(&models.StockOut{}).
		Where("inventory_id = ? AND status IN ?", id, []string{"DRAFT", "IN_PROGRESS"}).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&reservedStock).Error

	if err != nil {
		return 0, err
	}

	availableStock := inventory.PhysicalStock - reservedStock
	return availableStock, nil
}

func (r *InventoryRepository) UpdateAvailableStockFromCalculation(id uint) error {
	availableStock, err := r.CalculateAvailableStock(id)
	if err != nil {
		return err
	}

	return r.db.Model(&models.Inventory{}).
		Where("id = ?", id).
		Update("available_stock", availableStock).Error
}

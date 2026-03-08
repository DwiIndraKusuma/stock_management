package repositories

import (
	"smart-inventory-backend/internal/models"

	"gorm.io/gorm"
)

type StockOutRepository struct {
	db *gorm.DB
}

func NewStockOutRepository(db *gorm.DB) *StockOutRepository {
	return &StockOutRepository{db: db}
}

func (r *StockOutRepository) GetAll() ([]models.StockOut, error) {
	var stockOuts []models.StockOut
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").Find(&stockOuts).Error
	return stockOuts, err
}

func (r *StockOutRepository) GetByID(id uint) (*models.StockOut, error) {
	var stockOut models.StockOut
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").First(&stockOut, id).Error
	if err != nil {
		return nil, err
	}
	return &stockOut, nil
}

func (r *StockOutRepository) Create(stockOut *models.StockOut) error {
	return r.db.Create(stockOut).Error
}

func (r *StockOutRepository) Update(stockOut *models.StockOut) error {
	return r.db.Save(stockOut).Error
}

func (r *StockOutRepository) UpdateStatus(id uint, status models.StockOutStatus) error {
	return r.db.Model(&models.StockOut{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *StockOutRepository) GetDoneTransactions() ([]models.StockOut, error) {
	var stockOuts []models.StockOut
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").
		Where("status = ?", models.StockOutStatusDone).
		Order("created_at DESC").
		Find(&stockOuts).Error
	return stockOuts, err
}

func (r *StockOutRepository) GetReservedStock(inventoryID uint) (int, error) {
	var reservedStock int
	err := r.db.Model(&models.StockOut{}).
		Where("inventory_id = ? AND status IN ?", inventoryID, []string{"DRAFT", "IN_PROGRESS"}).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&reservedStock).Error
	return reservedStock, err
}

package repositories

import (
	"smart-inventory-backend/internal/models"

	"gorm.io/gorm"
)

type StockInRepository struct {
	db *gorm.DB
}

func NewStockInRepository(db *gorm.DB) *StockInRepository {
	return &StockInRepository{db: db}
}

func (r *StockInRepository) GetAll() ([]models.StockIn, error) {
	var stockIns []models.StockIn
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").Find(&stockIns).Error
	return stockIns, err
}

func (r *StockInRepository) GetByID(id uint) (*models.StockIn, error) {
	var stockIn models.StockIn
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").First(&stockIn, id).Error
	if err != nil {
		return nil, err
	}
	return &stockIn, nil
}

func (r *StockInRepository) Create(stockIn *models.StockIn) error {
	return r.db.Create(stockIn).Error
}

func (r *StockInRepository) Update(stockIn *models.StockIn) error {
	return r.db.Save(stockIn).Error
}

func (r *StockInRepository) UpdateStatus(id uint, status models.StockInStatus) error {
	return r.db.Model(&models.StockIn{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *StockInRepository) GetDoneTransactions() ([]models.StockIn, error) {
	var stockIns []models.StockIn
	err := r.db.Preload("Inventory").Preload("Inventory.Customer").
		Where("status = ?", models.StockInStatusDone).
		Order("created_at DESC").
		Find(&stockIns).Error
	return stockIns, err
}

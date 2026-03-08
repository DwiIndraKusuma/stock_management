package repositories

import (
	"smart-inventory-backend/internal/models"

	"gorm.io/gorm"
)

type TransactionLogRepository struct {
	db *gorm.DB
}

func NewTransactionLogRepository(db *gorm.DB) *TransactionLogRepository {
	return &TransactionLogRepository{db: db}
}

func (r *TransactionLogRepository) Create(log *models.TransactionLog) error {
	return r.db.Create(log).Error
}

func (r *TransactionLogRepository) GetByTransactionID(transactionType models.TransactionType, transactionID uint) ([]models.TransactionLog, error) {
	var logs []models.TransactionLog
	err := r.db.Where("transaction_type = ? AND transaction_id = ?", transactionType, transactionID).
		Order("created_at ASC").
		Find(&logs).Error
	return logs, err
}

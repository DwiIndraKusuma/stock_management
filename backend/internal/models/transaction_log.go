package models

import (
	"time"
)

type TransactionType string

const (
	TransactionTypeStockIn  TransactionType = "STOCK_IN"
	TransactionTypeStockOut TransactionType = "STOCK_OUT"
)

type TransactionLog struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	TransactionType TransactionType `gorm:"type:varchar(20);not null" json:"transaction_type"`
	TransactionID   uint            `gorm:"not null;index" json:"transaction_id"`
	InventoryID     uint            `gorm:"not null;index" json:"inventory_id"`
	Inventory       Inventory       `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
	OldStatus       string          `gorm:"type:varchar(20)" json:"old_status"`
	NewStatus       string          `gorm:"type:varchar(20);not null" json:"new_status"`
	Quantity        int             `gorm:"not null" json:"quantity"`
	CreatedAt       time.Time       `json:"created_at"`
}

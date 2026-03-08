package models

import (
	"time"

	"gorm.io/gorm"
)

type StockOutStatus string

const (
	StockOutStatusDraft      StockOutStatus = "DRAFT"
	StockOutStatusInProgress StockOutStatus = "IN_PROGRESS"
	StockOutStatusDone       StockOutStatus = "DONE"
	StockOutStatusCancelled  StockOutStatus = "CANCELLED"
)

type StockOut struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	InventoryID uint            `gorm:"not null;index" json:"inventory_id"`
	Inventory   Inventory       `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
	Quantity    int             `gorm:"not null" json:"quantity"`
	Status      StockOutStatus  `gorm:"type:varchar(20);default:'DRAFT';not null" json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   gorm.DeletedAt  `gorm:"index" json:"-"`
}

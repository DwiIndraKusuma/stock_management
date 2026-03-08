package models

import (
	"time"

	"gorm.io/gorm"
)

type StockInStatus string

const (
	StockInStatusCreated     StockInStatus = "CREATED"
	StockInStatusInProgress   StockInStatus = "IN_PROGRESS"
	StockInStatusDone        StockInStatus = "DONE"
	StockInStatusCancelled   StockInStatus = "CANCELLED"
)

type StockIn struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	InventoryID uint           `gorm:"not null;index" json:"inventory_id"`
	Inventory   Inventory      `gorm:"foreignKey:InventoryID" json:"inventory,omitempty"`
	Quantity    int            `gorm:"not null" json:"quantity"`
	Status      StockInStatus  `gorm:"type:varchar(20);default:'CREATED';not null" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

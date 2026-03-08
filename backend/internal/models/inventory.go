package models

import (
	"time"

	"gorm.io/gorm"
)

type Inventory struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	SKU            string         `gorm:"uniqueIndex;not null" json:"sku"`
	Name           string         `gorm:"not null" json:"name"`
	CustomerID     uint           `gorm:"not null;index" json:"customer_id"`
	Customer       Customer       `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	PhysicalStock  int            `gorm:"default:0;not null" json:"physical_stock"`
	AvailableStock int            `gorm:"default:0;not null" json:"available_stock"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	StockIns  []StockIn  `gorm:"foreignKey:InventoryID" json:"stock_ins,omitempty"`
	StockOuts []StockOut `gorm:"foreignKey:InventoryID" json:"stock_outs,omitempty"`
}

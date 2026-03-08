# AI Usage Report

## AI Tools Used

- **Cursor AI** - Primary AI coding assistant used throughout the development process

## Most Complex Prompt

The most complex prompt used during development was:

```
"Implement a two-phase commitment pattern for Stock Out transactions in the Go backend. 
Phase 1 (Allocation) should check available stock, create a DRAFT reservation, and reduce 
available_stock. Phase 2 (Execution) should convert DRAFT to IN_PROGRESS to DONE and reduce 
physical_stock. Include rollback logic if cancelled in IN_PROGRESS status. Use GORM transactions 
to ensure atomicity. The service should validate stock availability before allocation and 
properly calculate available stock by subtracting reserved stock (DRAFT + IN_PROGRESS stock_out 
quantities) from physical stock."
```

This prompt required the AI to:
1. Understand the two-phase commitment pattern
2. Implement complex business logic with multiple status transitions
3. Handle stock calculations and reservations
4. Ensure transaction safety with GORM
5. Implement rollback mechanisms

## Manual Modifications for Best Practices

### 1. GORM Transaction Handling in Stock Out Service

**AI Generated Code:**
The AI initially created a service method that used separate repository calls without proper transaction handling:

```go
func (s *StockOutService) Create(stockOut *models.StockOut) error {
    // Check available stock
    availableStock, err := s.inventoryRepo.CalculateAvailableStock(stockOut.InventoryID)
    // ... validation
    
    // Create stock out
    stockOut.Status = models.StockOutStatusDraft
    if err := s.stockOutRepo.Create(stockOut); err != nil {
        return err
    }
    
    // Update available stock separately
    return s.inventoryRepo.UpdateAvailableStock(stockOut.InventoryID, -stockOut.Quantity)
}
```

**Manual Modification:**
I modified this to use GORM transactions to ensure atomicity, preventing race conditions and ensuring data consistency:

```go
func (s *StockOutService) Create(stockOut *models.StockOut) error {
    // ... validation
    
    // Use transaction for two-phase commitment
    return s.db.Transaction(func(tx *gorm.DB) error {
        stockOut.Status = models.StockOutStatusDraft
        if err := tx.Create(stockOut).Error; err != nil {
            return err
        }

        // Update available stock (reserve it) using transaction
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
```

**Reason for Modification:**
- **Atomicity**: All operations (create stock_out, update inventory, create log) must succeed or fail together
- **Concurrency Safety**: Prevents race conditions when multiple requests try to allocate stock simultaneously
- **Data Consistency**: Ensures available_stock is always accurate
- **Best Practice**: Database transactions are essential for financial/inventory operations

### 2. Available Stock Calculation

**AI Generated Code:**
The AI initially calculated available stock in the service layer but didn't account for concurrent transactions:

```go
availableStock := inventory.PhysicalStock - reservedStock
```

**Manual Modification:**
I created a transaction-aware calculation method that uses the same transaction context:

```go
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
```

**Reason for Modification:**
- **Transaction Isolation**: Uses the same transaction context to see uncommitted changes
- **Accuracy**: Calculates reserved stock within the transaction, ensuring consistency
- **Reusability**: Can be used across different service methods

### 3. Error Handling in Frontend Stores

**AI Generated Code:**
The AI created stores with basic error handling but didn't properly clear errors on new actions:

```go
createStockIn: async (data) => {
    set({ loading: true });
    try {
        await stockInAPI.create(data);
        await get().fetchStockIns();
        set({ loading: false });
    } catch (error) {
        set({ error: handleApiError(error), loading: false });
    }
}
```

**Manual Modification:**
I added explicit error clearing at the start of actions to prevent stale error messages:

```go
createStockIn: async (data) => {
    set({ loading: true, error: null });
    try {
        await stockInAPI.create(data);
        await get().fetchStockIns();
        set({ loading: false });
    } catch (error) {
        set({ error: handleApiError(error), loading: false });
        throw error; // Re-throw to allow component-level handling
    }
}
```

**Reason for Modification:**
- **User Experience**: Prevents showing old error messages when new actions are attempted
- **Error State Management**: Properly manages error state lifecycle
- **Component Integration**: Allows components to handle errors appropriately

## Summary

The AI was very helpful in generating the initial structure and boilerplate code, but manual intervention was necessary to:
1. Ensure proper transaction handling for data consistency
2. Implement correct concurrency control mechanisms
3. Improve error handling and user experience
4. Follow Go and React best practices for production-ready code

The modifications ensure the system is robust, maintainable, and follows industry best practices for inventory management systems.

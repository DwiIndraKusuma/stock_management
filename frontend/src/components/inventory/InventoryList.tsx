import { useEffect } from 'react';
import { useInventoryStore } from '../../stores/inventoryStore';
import FilterBar from '../common/FilterBar';
import Table, { TableHeader, TableBody, TableRow, TableCell } from '../common/Table';
import StockAdjustmentModal from './StockAdjustmentModal';
import './InventoryList.css';

export default function InventoryList() {
  const {
    inventories,
    filters,
    loading,
    error,
    fetchInventories,
    setFilters,
    clearError,
  } = useInventoryStore();

  useEffect(() => {
    fetchInventories();
  }, [fetchInventories]);

  useEffect(() => {
    const timeout = setTimeout(() => {
      fetchInventories();
    }, 300);

    return () => clearTimeout(timeout);
  }, [filters, fetchInventories]);

  const handleFilterChange = (newFilters: Partial<typeof filters>) => {
    setFilters(newFilters);
  };

  const handleReset = () => {
    setFilters({ name: '', sku: '', customer_id: null });
  };

  if (loading && inventories.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="inventory-list">
      <h1>Inventory Management</h1>

      {error && (
        <div className="error-message">
          {error}
          <button onClick={clearError}>×</button>
        </div>
      )}

      <FilterBar
        filters={filters}
        onFilterChange={handleFilterChange}
        onReset={handleReset}
      />

      <Table>
        <TableHeader>
          <TableRow>
            <TableCell header>ID</TableCell>
            <TableCell header>SKU</TableCell>
            <TableCell header>Name</TableCell>
            <TableCell header>Customer</TableCell>
            <TableCell header>Physical Stock</TableCell>
            <TableCell header>Available Stock</TableCell>
            <TableCell header>Actions</TableCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {inventories.map((inventory) => (
            <TableRow key={inventory.id}>
              <TableCell>{inventory.id}</TableCell>
              <TableCell>{inventory.sku}</TableCell>
              <TableCell>{inventory.name}</TableCell>
              <TableCell>{inventory.customer?.name || '-'}</TableCell>
              <TableCell>{inventory.physical_stock}</TableCell>
              <TableCell>{inventory.available_stock}</TableCell>
              <TableCell>
                <StockAdjustmentModal inventory={inventory} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      {inventories.length === 0 && !loading && (
        <div className="empty-state">No inventory items found</div>
      )}
    </div>
  );
}

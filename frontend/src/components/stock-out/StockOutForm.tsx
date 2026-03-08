import { useState, useEffect } from 'react';
import { useStockOutStore } from '../../stores/stockOutStore';
import { useInventoryStore } from '../../stores/inventoryStore';
import '../common/Button.css';
import './StockOutForm.css';

export default function StockOutForm() {
  const [isOpen, setIsOpen] = useState(false);
  const [inventoryId, setInventoryId] = useState('');
  const [quantity, setQuantity] = useState('');
  const { allocateStock, loading, error, clearError } = useStockOutStore();
  const { inventories, fetchInventories } = useInventoryStore();

  useEffect(() => {
    fetchInventories();
  }, [fetchInventories]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    try {
      await allocateStock({
        inventory_id: parseInt(inventoryId),
        quantity: parseInt(quantity),
      });
      setIsOpen(false);
      setInventoryId('');
      setQuantity('');
    } catch (err) {
      // Error handled by store
    }
  };

  const selectedInventory = inventories.find((inv) => inv.id === parseInt(inventoryId));

  return (
    <>
      <button className="btn btn-primary" onClick={() => setIsOpen(true)}>
        + New Stock Out
      </button>

      {isOpen && (
        <div className="modal-overlay" onClick={() => setIsOpen(false)}>
          <div className="modal-content" onClick={(e) => e.stopPropagation()}>
            <h2>Allocate Stock Out (Phase 1: Draft)</h2>
            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label htmlFor="inventory">Inventory:</label>
                <select
                  id="inventory"
                  value={inventoryId}
                  onChange={(e) => setInventoryId(e.target.value)}
                  required
                >
                  <option value="">Select inventory...</option>
                  {inventories.map((inv) => (
                    <option key={inv.id} value={inv.id}>
                      {inv.name} ({inv.sku}) - Available: {inv.available_stock}
                    </option>
                  ))}
                </select>
              </div>
              {selectedInventory && (
                <div className="info-box">
                  <p>
                    <strong>Available Stock:</strong> {selectedInventory.available_stock}
                  </p>
                  <p>
                    <strong>Physical Stock:</strong> {selectedInventory.physical_stock}
                  </p>
                </div>
              )}
              <div className="form-group">
                <label htmlFor="quantity">Quantity:</label>
                <input
                  id="quantity"
                  type="number"
                  value={quantity}
                  onChange={(e) => setQuantity(e.target.value)}
                  min="1"
                  max={selectedInventory?.available_stock || undefined}
                  required
                />
              </div>
              {error && <div className="error-message">{error}</div>}
              <div className="modal-actions">
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setIsOpen(false)}
                >
                  Cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={loading}>
                  {loading ? 'Allocating...' : 'Allocate (Draft)'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </>
  );
}

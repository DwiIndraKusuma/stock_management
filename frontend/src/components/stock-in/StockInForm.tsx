import { useState, useEffect } from 'react';
import { useStockInStore } from '../../stores/stockInStore';
import { useInventoryStore } from '../../stores/inventoryStore';
import '../common/Button.css';
import './StockInForm.css';

export default function StockInForm() {
  const [isOpen, setIsOpen] = useState(false);
  const [inventoryId, setInventoryId] = useState('');
  const [quantity, setQuantity] = useState('');
  const { createStockIn, loading, error, clearError } = useStockInStore();
  const { inventories, fetchInventories } = useInventoryStore();

  useEffect(() => {
    fetchInventories();
  }, [fetchInventories]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    try {
      await createStockIn({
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

  return (
    <>
      <button className="btn btn-primary" onClick={() => setIsOpen(true)}>
        + New Stock In
      </button>

      {isOpen && (
        <div className="modal-overlay" onClick={() => setIsOpen(false)}>
          <div className="modal-content" onClick={(e) => e.stopPropagation()}>
            <h2>Create Stock In Transaction</h2>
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
                      {inv.name} ({inv.sku})
                    </option>
                  ))}
                </select>
              </div>
              <div className="form-group">
                <label htmlFor="quantity">Quantity:</label>
                <input
                  id="quantity"
                  type="number"
                  value={quantity}
                  onChange={(e) => setQuantity(e.target.value)}
                  min="1"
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
                  {loading ? 'Creating...' : 'Create'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </>
  );
}

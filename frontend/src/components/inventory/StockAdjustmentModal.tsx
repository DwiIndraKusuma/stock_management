import { useState } from 'react';
import { useInventoryStore } from '../../stores/inventoryStore';
import '../common/Button.css';
import './StockAdjustmentModal.css';

interface StockAdjustmentModalProps {
  inventory: {
    id: number;
    name: string;
    physical_stock: number;
  };
}

export default function StockAdjustmentModal({ inventory }: StockAdjustmentModalProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [newStock, setNewStock] = useState(inventory.physical_stock.toString());
  const { adjustStock, loading, error, clearError } = useInventoryStore();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    clearError();
    try {
      await adjustStock(inventory.id, parseInt(newStock));
      setIsOpen(false);
    } catch (err) {
      // Error handled by store
    }
  };

  return (
    <>
      <button className="btn btn-primary" onClick={() => setIsOpen(true)}>
        Adjust Stock
      </button>

      {isOpen && (
        <div className="modal-overlay" onClick={() => setIsOpen(false)}>
          <div className="modal-content" onClick={(e) => e.stopPropagation()}>
            <h2>Adjust Stock - {inventory.name}</h2>
            <form onSubmit={handleSubmit}>
              <div className="form-group">
                <label htmlFor="current-stock">Current Stock:</label>
                <input
                  id="current-stock"
                  type="number"
                  value={inventory.physical_stock}
                  disabled
                />
              </div>
              <div className="form-group">
                <label htmlFor="new-stock">New Stock:</label>
                <input
                  id="new-stock"
                  type="number"
                  value={newStock}
                  onChange={(e) => setNewStock(e.target.value)}
                  min="0"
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
                  {loading ? 'Saving...' : 'Save'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </>
  );
}

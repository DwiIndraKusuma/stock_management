import { useEffect } from 'react';
import { useStockInStore } from '../../stores/stockInStore';
import Table, { TableHeader, TableBody, TableRow, TableCell } from '../common/Table';
import StockInForm from './StockInForm';
import StockInStatusBadge from './StockInStatusBadge';
import '../common/Button.css';
import './StockInList.css';

export default function StockInList() {
  const { stockIns, loading, error, fetchStockIns, clearError } = useStockInStore();

  useEffect(() => {
    fetchStockIns();
  }, [fetchStockIns]);

  if (loading && stockIns.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="stock-in-list">
      <div className="page-header">
        <h1>Stock In Transactions</h1>
        <StockInForm />
      </div>

      {error && (
        <div className="error-message">
          {error}
          <button onClick={clearError}>×</button>
        </div>
      )}

      <Table>
        <TableHeader>
          <TableRow>
            <TableCell header>ID</TableCell>
            <TableCell header>Inventory</TableCell>
            <TableCell header>Quantity</TableCell>
            <TableCell header>Status</TableCell>
            <TableCell header>Created At</TableCell>
            <TableCell header>Actions</TableCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {stockIns.map((stockIn) => (
            <TableRow key={stockIn.id}>
              <TableCell>{stockIn.id}</TableCell>
              <TableCell>
                {stockIn.inventory?.name} ({stockIn.inventory?.sku})
              </TableCell>
              <TableCell>{stockIn.quantity}</TableCell>
              <TableCell>
                <StockInStatusBadge status={stockIn.status} />
              </TableCell>
              <TableCell>{new Date(stockIn.created_at).toLocaleString()}</TableCell>
              <TableCell>
                <StockInActions stockIn={stockIn} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      {stockIns.length === 0 && !loading && (
        <div className="empty-state">No stock in transactions found</div>
      )}
    </div>
  );
}

function StockInActions({ stockIn }: { stockIn: { id: number; status: string } }) {
  const { updateStatus, cancelTransaction, loading } = useStockInStore();

  const handleStatusUpdate = async (newStatus: string) => {
    await updateStatus(stockIn.id, newStatus as any);
  };

  const handleCancel = async () => {
    if (window.confirm('Are you sure you want to cancel this transaction?')) {
      await cancelTransaction(stockIn.id);
    }
  };

  return (
    <div className="action-buttons">
      {stockIn.status === 'CREATED' && (
        <button
          className="btn btn-primary"
          onClick={() => handleStatusUpdate('IN_PROGRESS')}
          disabled={loading}
        >
          Start
        </button>
      )}
      {stockIn.status === 'IN_PROGRESS' && (
        <button
          className="btn btn-success"
          onClick={() => handleStatusUpdate('DONE')}
          disabled={loading}
        >
          Complete
        </button>
      )}
      {stockIn.status !== 'DONE' && stockIn.status !== 'CANCELLED' && (
        <button
          className="btn btn-danger"
          onClick={handleCancel}
          disabled={loading}
        >
          Cancel
        </button>
      )}
    </div>
  );
}

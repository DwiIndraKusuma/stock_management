import { useEffect } from 'react';
import { useStockOutStore } from '../../stores/stockOutStore';
import Table, { TableHeader, TableBody, TableRow, TableCell } from '../common/Table';
import StockOutForm from './StockOutForm';
import StockOutStatusBadge from './StockOutStatusBadge';
import '../common/Button.css';
import './StockOutList.css';

export default function StockOutList() {
  const { stockOuts, loading, error, fetchStockOuts, clearError } = useStockOutStore();

  useEffect(() => {
    fetchStockOuts();
  }, [fetchStockOuts]);

  if (loading && stockOuts.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="stock-out-list">
      <div className="page-header">
        <h1>Stock Out Transactions</h1>
        <StockOutForm />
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
          {stockOuts.map((stockOut) => (
            <TableRow key={stockOut.id}>
              <TableCell>{stockOut.id}</TableCell>
              <TableCell>
                {stockOut.inventory?.name} ({stockOut.inventory?.sku})
              </TableCell>
              <TableCell>{stockOut.quantity}</TableCell>
              <TableCell>
                <StockOutStatusBadge status={stockOut.status} />
              </TableCell>
              <TableCell>{new Date(stockOut.created_at).toLocaleString()}</TableCell>
              <TableCell>
                <StockOutActions stockOut={stockOut} />
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      {stockOuts.length === 0 && !loading && (
        <div className="empty-state">No stock out transactions found</div>
      )}
    </div>
  );
}

function StockOutActions({ stockOut }: { stockOut: { id: number; status: string } }) {
  const { executeTransaction, cancelTransaction, loading } = useStockOutStore();

  const handleStatusUpdate = async (newStatus: string) => {
    await executeTransaction(stockOut.id, newStatus as any);
  };

  const handleCancel = async () => {
    if (window.confirm('Are you sure you want to cancel this transaction?')) {
      await cancelTransaction(stockOut.id);
    }
  };

  return (
    <div className="action-buttons">
      {stockOut.status === 'DRAFT' && (
        <button
          className="btn btn-primary"
          onClick={() => handleStatusUpdate('IN_PROGRESS')}
          disabled={loading}
        >
          Execute
        </button>
      )}
      {stockOut.status === 'IN_PROGRESS' && (
        <button
          className="btn btn-success"
          onClick={() => handleStatusUpdate('DONE')}
          disabled={loading}
        >
          Complete
        </button>
      )}
      {stockOut.status !== 'DONE' && stockOut.status !== 'CANCELLED' && (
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

import { useEffect } from 'react';
import { useReportStore } from '../../stores/reportStore';
import Table, { TableHeader, TableBody, TableRow, TableCell } from '../common/Table';
import './Reports.css';

export default function StockOutReport() {
  const { stockOutReports, loading, error, fetchStockOutReport, clearError } =
    useReportStore();

  useEffect(() => {
    fetchStockOutReport();
  }, [fetchStockOutReport]);

  if (loading && stockOutReports.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="report-page">
      <h1>Stock Out Transaction Report</h1>
      <p className="report-description">
        This report shows all completed (DONE) stock out transactions.
      </p>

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
            <TableCell header>SKU</TableCell>
            <TableCell header>Quantity</TableCell>
            <TableCell header>Completed At</TableCell>
          </TableRow>
        </TableHeader>
        <TableBody>
          {stockOutReports.map((report) => (
            <TableRow key={report.id}>
              <TableCell>{report.id}</TableCell>
              <TableCell>{report.inventory?.name}</TableCell>
              <TableCell>{report.inventory?.sku}</TableCell>
              <TableCell>{report.quantity}</TableCell>
              <TableCell>{new Date(report.updated_at).toLocaleString()}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>

      {stockOutReports.length === 0 && !loading && (
        <div className="empty-state">No completed stock out transactions found</div>
      )}
    </div>
  );
}

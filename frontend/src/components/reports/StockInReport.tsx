import { useEffect } from 'react';
import { useReportStore } from '../../stores/reportStore';
import Table, { TableHeader, TableBody, TableRow, TableCell } from '../common/Table';
import './Reports.css';

export default function StockInReport() {
  const { stockInReports, loading, error, fetchStockInReport, clearError } =
    useReportStore();

  useEffect(() => {
    fetchStockInReport();
  }, [fetchStockInReport]);

  if (loading && stockInReports.length === 0) {
    return <div className="loading">Loading...</div>;
  }

  return (
    <div className="report-page">
      <h1>Stock In Transaction Report</h1>
      <p className="report-description">
        This report shows all completed (DONE) stock in transactions.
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
          {stockInReports.map((report) => (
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

      {stockInReports.length === 0 && !loading && (
        <div className="empty-state">No completed stock in transactions found</div>
      )}
    </div>
  );
}

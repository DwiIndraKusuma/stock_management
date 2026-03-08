import { BrowserRouter, Routes, Route } from 'react-router-dom';
import Layout from './components/common/Layout';
import InventoryList from './components/inventory/InventoryList';
import StockInList from './components/stock-in/StockInList';
import StockOutList from './components/stock-out/StockOutList';
import StockInReport from './components/reports/StockInReport';
import StockOutReport from './components/reports/StockOutReport';
import './App.css';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<InventoryList />} />
          <Route path="stock-in" element={<StockInList />} />
          <Route path="stock-out" element={<StockOutList />} />
          <Route path="reports" element={<ReportsPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

function ReportsPage() {
  return (
    <div>
      <div style={{ marginBottom: '2rem' }}>
        <h1>Reports</h1>
        <div style={{ display: 'flex', gap: '1rem', marginTop: '1rem' }}>
          <a href="#stock-in-report" style={{ padding: '0.5rem 1rem', background: '#2563eb', color: 'white', textDecoration: 'none', borderRadius: '4px' }}>
            Stock In Report
          </a>
          <a href="#stock-out-report" style={{ padding: '0.5rem 1rem', background: '#2563eb', color: 'white', textDecoration: 'none', borderRadius: '4px' }}>
            Stock Out Report
          </a>
        </div>
      </div>
      <div id="stock-in-report" style={{ marginBottom: '3rem' }}>
        <StockInReport />
      </div>
      <div id="stock-out-report">
        <StockOutReport />
      </div>
    </div>
  );
}

export default App;

import { Link, Outlet } from 'react-router-dom';
import './Layout.css';

export default function Layout() {
  return (
    <div className="layout">
      <nav className="navbar">
        <div className="nav-brand">Smart Inventory</div>
        <div className="nav-links">
          <Link to="/">Inventory</Link>
          <Link to="/stock-in">Stock In</Link>
          <Link to="/stock-out">Stock Out</Link>
          <Link to="/reports">Reports</Link>
        </div>
      </nav>
      <main className="main-content">
        <Outlet />
      </main>
    </div>
  );
}

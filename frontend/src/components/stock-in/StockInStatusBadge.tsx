import './StockInStatusBadge.css';
import type { StockInStatus } from '../../types';

interface StockInStatusBadgeProps {
  status: StockInStatus;
}

export default function StockInStatusBadge({ status }: StockInStatusBadgeProps) {
  const getStatusClass = (status: StockInStatus) => {
    switch (status) {
      case 'CREATED':
        return 'status-created';
      case 'IN_PROGRESS':
        return 'status-in-progress';
      case 'DONE':
        return 'status-done';
      case 'CANCELLED':
        return 'status-cancelled';
      default:
        return '';
    }
  };

  return <span className={`status-badge ${getStatusClass(status)}`}>{status}</span>;
}

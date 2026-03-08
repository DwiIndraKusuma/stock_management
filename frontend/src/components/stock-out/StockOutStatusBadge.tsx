import './StockOutStatusBadge.css';
import type { StockOutStatus } from '../../types';

interface StockOutStatusBadgeProps {
  status: StockOutStatus;
}

export default function StockOutStatusBadge({ status }: StockOutStatusBadgeProps) {
  const getStatusClass = (status: StockOutStatus) => {
    switch (status) {
      case 'DRAFT':
        return 'status-draft';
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

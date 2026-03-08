import './FilterBar.css';

interface FilterBarProps {
  filters: {
    name: string;
    sku: string;
    customer_id: number | null;
  };
  onFilterChange: (filters: Partial<FilterBarProps['filters']>) => void;
  onReset: () => void;
}

export default function FilterBar({ filters, onFilterChange, onReset }: FilterBarProps) {
  return (
    <div className="filter-bar">
      <div className="filter-group">
        <label htmlFor="name-filter">Name:</label>
        <input
          id="name-filter"
          type="text"
          value={filters.name}
          onChange={(e) => onFilterChange({ name: e.target.value })}
          placeholder="Search by name..."
        />
      </div>
      <div className="filter-group">
        <label htmlFor="sku-filter">SKU:</label>
        <input
          id="sku-filter"
          type="text"
          value={filters.sku}
          onChange={(e) => onFilterChange({ sku: e.target.value })}
          placeholder="Search by SKU..."
        />
      </div>
      <div className="filter-group">
        <label htmlFor="customer-filter">Customer ID:</label>
        <input
          id="customer-filter"
          type="number"
          value={filters.customer_id || ''}
          onChange={(e) =>
            onFilterChange({
              customer_id: e.target.value ? parseInt(e.target.value) : null,
            })
          }
          placeholder="Customer ID..."
        />
      </div>
      <button className="btn btn-secondary" onClick={onReset}>
        Reset
      </button>
    </div>
  );
}

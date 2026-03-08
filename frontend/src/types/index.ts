export interface Customer {
  id: number;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface Inventory {
  id: number;
  sku: string;
  name: string;
  customer_id: number;
  customer?: Customer;
  physical_stock: number;
  available_stock: number;
  created_at: string;
  updated_at: string;
}

export type StockInStatus = 'CREATED' | 'IN_PROGRESS' | 'DONE' | 'CANCELLED';

export interface StockIn {
  id: number;
  inventory_id: number;
  inventory?: Inventory;
  quantity: number;
  status: StockInStatus;
  created_at: string;
  updated_at: string;
}

export type StockOutStatus = 'DRAFT' | 'IN_PROGRESS' | 'DONE' | 'CANCELLED';

export interface StockOut {
  id: number;
  inventory_id: number;
  inventory?: Inventory;
  quantity: number;
  status: StockOutStatus;
  created_at: string;
  updated_at: string;
}

export interface ApiResponse<T> {
  data: T;
  count?: number;
  message?: string;
}

export interface ApiError {
  error: string;
}

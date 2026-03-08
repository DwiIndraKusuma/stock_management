import axios, { AxiosInstance } from 'axios';
import type {
  Inventory,
  StockIn,
  StockOut,
  ApiResponse,
  ApiError,
} from '../types';

const api: AxiosInstance = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Inventory API
export const inventoryAPI = {
  getAll: async (params?: { name?: string; sku?: string; customer_id?: number }): Promise<Inventory[]> => {
    const response = await api.get<ApiResponse<Inventory[]>>('/inventory', { params });
    return response.data.data;
  },

  getById: async (id: number): Promise<Inventory> => {
    const response = await api.get<ApiResponse<Inventory>>(`/inventory/${id}`);
    return response.data.data;
  },

  adjustStock: async (id: number, stock: number): Promise<void> => {
    await api.put(`/inventory/${id}/adjust`, { stock });
  },
};

// Stock In API
export const stockInAPI = {
  getAll: async (): Promise<StockIn[]> => {
    const response = await api.get<ApiResponse<StockIn[]>>('/stock-in');
    return response.data.data;
  },

  getById: async (id: number): Promise<StockIn> => {
    const response = await api.get<ApiResponse<StockIn>>(`/stock-in/${id}`);
    return response.data.data;
  },

  create: async (data: { inventory_id: number; quantity: number }): Promise<StockIn> => {
    const response = await api.post<ApiResponse<StockIn>>('/stock-in', data);
    return response.data.data;
  },

  updateStatus: async (id: number, status: StockIn['status']): Promise<void> => {
    await api.put(`/stock-in/${id}/status`, { status });
  },

  cancel: async (id: number): Promise<void> => {
    await api.delete(`/stock-in/${id}`);
  },
};

// Stock Out API
export const stockOutAPI = {
  getAll: async (): Promise<StockOut[]> => {
    const response = await api.get<ApiResponse<StockOut[]>>('/stock-out');
    return response.data.data;
  },

  getById: async (id: number): Promise<StockOut> => {
    const response = await api.get<ApiResponse<StockOut>>(`/stock-out/${id}`);
    return response.data.data;
  },

  create: async (data: { inventory_id: number; quantity: number }): Promise<StockOut> => {
    const response = await api.post<ApiResponse<StockOut>>('/stock-out', data);
    return response.data.data;
  },

  updateStatus: async (id: number, status: StockOut['status']): Promise<void> => {
    await api.put(`/stock-out/${id}/status`, { status });
  },

  cancel: async (id: number): Promise<void> => {
    await api.delete(`/stock-out/${id}`);
  },
};

// Report API
export const reportAPI = {
  getStockInReport: async (): Promise<StockIn[]> => {
    const response = await api.get<ApiResponse<StockIn[]>>('/reports/stock-in');
    return response.data.data;
  },

  getStockOutReport: async (): Promise<StockOut[]> => {
    const response = await api.get<ApiResponse<StockOut[]>>('/reports/stock-out');
    return response.data.data;
  },
};

// Error handler
export const handleApiError = (error: unknown): string => {
  if (axios.isAxiosError(error)) {
    const apiError = error.response?.data as ApiError;
    return apiError?.error || error.message || 'An error occurred';
  }
  return 'An unexpected error occurred';
};

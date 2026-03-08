import { create } from 'zustand';
import { stockOutAPI, handleApiError } from '../services/api';
import type { StockOut, StockOutStatus } from '../types';

interface StockOutState {
  stockOuts: StockOut[];
  selectedStockOut: StockOut | null;
  loading: boolean;
  error: string | null;

  // Actions
  fetchStockOuts: () => Promise<void>;
  fetchStockOutById: (id: number) => Promise<void>;
  allocateStock: (data: { inventory_id: number; quantity: number }) => Promise<void>;
  executeTransaction: (id: number, status: StockOutStatus) => Promise<void>;
  cancelTransaction: (id: number) => Promise<void>;
  setSelectedStockOut: (stockOut: StockOut | null) => void;
  clearError: () => void;
}

export const useStockOutStore = create<StockOutState>((set, get) => ({
  stockOuts: [],
  selectedStockOut: null,
  loading: false,
  error: null,

  fetchStockOuts: async () => {
    set({ loading: true, error: null });
    try {
      const stockOuts = await stockOutAPI.getAll();
      set({ stockOuts, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  fetchStockOutById: async (id: number) => {
    set({ loading: true, error: null });
    try {
      const stockOut = await stockOutAPI.getById(id);
      set({ selectedStockOut: stockOut, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  allocateStock: async (data) => {
    set({ loading: true, error: null });
    try {
      await stockOutAPI.create(data);
      await get().fetchStockOuts();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  executeTransaction: async (id: number, status: StockOutStatus) => {
    set({ loading: true, error: null });
    try {
      await stockOutAPI.updateStatus(id, status);
      await get().fetchStockOuts();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  cancelTransaction: async (id: number) => {
    set({ loading: true, error: null });
    try {
      await stockOutAPI.cancel(id);
      await get().fetchStockOuts();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  setSelectedStockOut: (stockOut) => {
    set({ selectedStockOut: stockOut });
  },

  clearError: () => {
    set({ error: null });
  },
}));

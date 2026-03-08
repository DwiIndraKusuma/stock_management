import { create } from 'zustand';
import { stockInAPI, handleApiError } from '../services/api';
import type { StockIn, StockInStatus } from '../types';

interface StockInState {
  stockIns: StockIn[];
  selectedStockIn: StockIn | null;
  loading: boolean;
  error: string | null;

  // Actions
  fetchStockIns: () => Promise<void>;
  fetchStockInById: (id: number) => Promise<void>;
  createStockIn: (data: { inventory_id: number; quantity: number }) => Promise<void>;
  updateStatus: (id: number, status: StockInStatus) => Promise<void>;
  cancelTransaction: (id: number) => Promise<void>;
  setSelectedStockIn: (stockIn: StockIn | null) => void;
  clearError: () => void;
}

export const useStockInStore = create<StockInState>((set, get) => ({
  stockIns: [],
  selectedStockIn: null,
  loading: false,
  error: null,

  fetchStockIns: async () => {
    set({ loading: true, error: null });
    try {
      const stockIns = await stockInAPI.getAll();
      set({ stockIns, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  fetchStockInById: async (id: number) => {
    set({ loading: true, error: null });
    try {
      const stockIn = await stockInAPI.getById(id);
      set({ selectedStockIn: stockIn, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  createStockIn: async (data) => {
    set({ loading: true, error: null });
    try {
      await stockInAPI.create(data);
      await get().fetchStockIns();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  updateStatus: async (id: number, status: StockInStatus) => {
    set({ loading: true, error: null });
    try {
      await stockInAPI.updateStatus(id, status);
      await get().fetchStockIns();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  cancelTransaction: async (id: number) => {
    set({ loading: true, error: null });
    try {
      await stockInAPI.cancel(id);
      await get().fetchStockIns();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  setSelectedStockIn: (stockIn) => {
    set({ selectedStockIn: stockIn });
  },

  clearError: () => {
    set({ error: null });
  },
}));

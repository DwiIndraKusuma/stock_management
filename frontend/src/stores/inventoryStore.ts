import { create } from 'zustand';
import { inventoryAPI, handleApiError } from '../services/api';
import type { Inventory } from '../types';

interface InventoryState {
  inventories: Inventory[];
  selectedInventory: Inventory | null;
  filters: {
    name: string;
    sku: string;
    customer_id: number | null;
  };
  loading: boolean;
  error: string | null;

  // Actions
  fetchInventories: () => Promise<void>;
  fetchInventoryById: (id: number) => Promise<void>;
  adjustStock: (id: number, stock: number) => Promise<void>;
  setFilters: (filters: Partial<InventoryState['filters']>) => void;
  setSelectedInventory: (inventory: Inventory | null) => void;
  clearError: () => void;
}

export const useInventoryStore = create<InventoryState>((set, get) => ({
  inventories: [],
  selectedInventory: null,
  filters: {
    name: '',
    sku: '',
    customer_id: null,
  },
  loading: false,
  error: null,

  fetchInventories: async () => {
    set({ loading: true, error: null });
    try {
      const { filters } = get();
      const inventories = await inventoryAPI.getAll({
        name: filters.name || undefined,
        sku: filters.sku || undefined,
        customer_id: filters.customer_id || undefined,
      });
      set({ inventories, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  fetchInventoryById: async (id: number) => {
    set({ loading: true, error: null });
    try {
      const inventory = await inventoryAPI.getById(id);
      set({ selectedInventory: inventory, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  adjustStock: async (id: number, stock: number) => {
    set({ loading: true, error: null });
    try {
      await inventoryAPI.adjustStock(id, stock);
      await get().fetchInventories();
      set({ loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
      throw error;
    }
  },

  setFilters: (newFilters) => {
    set((state) => ({
      filters: { ...state.filters, ...newFilters },
    }));
  },

  setSelectedInventory: (inventory) => {
    set({ selectedInventory: inventory });
  },

  clearError: () => {
    set({ error: null });
  },
}));

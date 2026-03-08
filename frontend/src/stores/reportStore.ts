import { create } from 'zustand';
import { reportAPI, handleApiError } from '../services/api';
import type { StockIn, StockOut } from '../types';

interface ReportState {
  stockInReports: StockIn[];
  stockOutReports: StockOut[];
  loading: boolean;
  error: string | null;

  // Actions
  fetchStockInReport: () => Promise<void>;
  fetchStockOutReport: () => Promise<void>;
  clearError: () => void;
}

export const useReportStore = create<ReportState>((set) => ({
  stockInReports: [],
  stockOutReports: [],
  loading: false,
  error: null,

  fetchStockInReport: async () => {
    set({ loading: true, error: null });
    try {
      const reports = await reportAPI.getStockInReport();
      set({ stockInReports: reports, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  fetchStockOutReport: async () => {
    set({ loading: true, error: null });
    try {
      const reports = await reportAPI.getStockOutReport();
      set({ stockOutReports: reports, loading: false });
    } catch (error) {
      set({ error: handleApiError(error), loading: false });
    }
  },

  clearError: () => {
    set({ error: null });
  },
}));

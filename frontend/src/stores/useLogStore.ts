import { create } from 'zustand';
import { GetLogs, ClearLogs } from '../../wailsjs/go/main/App';
import { callBinding } from '../lib/wails';

export type LogLevel = 'info' | 'ok' | 'warn' | 'error' | 'captcha';

export interface LogEntry {
  id: number;
  taskId: number | null;
  level: LogLevel;
  message: string;
  createdAt: string;
}

interface LogState {
  logs: LogEntry[];
  maxLogs: number;
  addLog: (entry: LogEntry) => void;
  clearLogs: () => void;
  getTaskLogs: (taskId: number) => LogEntry[];
  loadLogs: (limit: number) => Promise<void>;
  clearAllLogs: () => Promise<void>;
}

export const useLogStore = create<LogState>((set, get) => ({
  logs: [],
  maxLogs: 500,

  addLog: (entry) =>
    set((state) => {
      const next = [...state.logs, entry];
      if (next.length > state.maxLogs) {
        return { logs: next.slice(next.length - state.maxLogs) };
      }
      return { logs: next };
    }),

  clearLogs: () => set({ logs: [] }),

  getTaskLogs: (taskId) => get().logs.filter((l) => l.taskId === taskId),

  loadLogs: async (limit: number) => {
    try {
      const entries = await callBinding(() => GetLogs(limit), []);
      const mapped: LogEntry[] = entries.map((e) => ({
        id: e.id,
        taskId: e.task_id ?? null,
        level: e.level as LogLevel,
        message: e.message,
        createdAt: e.created_at,
      }));
      set({ logs: mapped });
    } catch (e) {
      console.warn('[Logs] Failed to load:', e);
    }
  },

  clearAllLogs: async () => {
    try {
      await callBinding(() => ClearLogs(), undefined as void);
      set({ logs: [] });
    } catch (e) {
      console.warn('[Logs] Failed to clear:', e);
      throw e;
    }
  },
}));

import { create } from 'zustand';

export type QueueStatus = 'idle' | 'running' | 'paused';

interface QueueState {
  status: QueueStatus;
  totalTasks: number;
  completedTasks: number;
  failedTasks: number;
  currentTaskId: number | null;
  setStatus: (status: QueueStatus) => void;
  setProgress: (total: number, completed: number, failed: number) => void;
  setCurrentTask: (id: number | null) => void;
  reset: () => void;
}

export const useQueueStore = create<QueueState>((set) => ({
  status: 'idle',
  totalTasks: 0,
  completedTasks: 0,
  failedTasks: 0,
  currentTaskId: null,

  setStatus: (status) => set({ status }),

  setProgress: (total, completed, failed) =>
    set({ totalTasks: total, completedTasks: completed, failedTasks: failed }),

  setCurrentTask: (id) => set({ currentTaskId: id }),

  reset: () =>
    set({
      status: 'idle',
      totalTasks: 0,
      completedTasks: 0,
      failedTasks: 0,
      currentTaskId: null,
    }),
}));

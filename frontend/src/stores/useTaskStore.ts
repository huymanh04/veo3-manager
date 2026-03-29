import { create } from 'zustand';

export type TaskStatus = 'pending' | 'running' | 'success' | 'error' | 'cancelled';

export interface TaskOutput {
  id: number;
  filePath: string;
  fileType: 'image' | 'video';
  thumbnailPath: string;
}

export interface Task {
  id: number;
  projectId: number;
  type: string;
  prompt: string;
  status: TaskStatus;
  model: string;
  configJson: string;
  retryCount: number;
  createdAt: string;
  updatedAt: string;
  outputs: TaskOutput[];
}

interface TaskState {
  tasks: Task[];
  selectedIds: Set<number>;
  previewTaskId: number | null;
  setTasks: (tasks: Task[]) => void;
  addTasks: (tasks: Task[]) => void;
  updateTask: (id: number, updates: Partial<Task>) => void;
  removeTask: (ids: number[]) => void;
  toggleSelect: (id: number) => void;
  selectAll: () => void;
  deselectAll: () => void;
  setPreviewTask: (id: number | null) => void;
  getSelectedTasks: () => Task[];
}

export const useTaskStore = create<TaskState>((set, get) => ({
  tasks: [],
  selectedIds: new Set(),
  previewTaskId: null,

  setTasks: (tasks) => set({ tasks }),

  addTasks: (tasks) => set((state) => ({ tasks: [...state.tasks, ...tasks] })),

  updateTask: (id, updates) =>
    set((state) => ({
      tasks: state.tasks.map((t) => (t.id === id ? { ...t, ...updates } : t)),
    })),

  removeTask: (ids) =>
    set((state) => {
      const idSet = new Set(ids);
      const newSelected = new Set(state.selectedIds);
      ids.forEach((id) => newSelected.delete(id));
      return {
        tasks: state.tasks.filter((t) => !idSet.has(t.id)),
        selectedIds: newSelected,
        previewTaskId: state.previewTaskId && idSet.has(state.previewTaskId) ? null : state.previewTaskId,
      };
    }),

  toggleSelect: (id) =>
    set((state) => {
      const next = new Set(state.selectedIds);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return { selectedIds: next };
    }),

  selectAll: () =>
    set((state) => ({
      selectedIds: new Set(state.tasks.map((t) => t.id)),
    })),

  deselectAll: () => set({ selectedIds: new Set() }),

  setPreviewTask: (id) => set({ previewTaskId: id }),

  getSelectedTasks: () => {
    const { tasks, selectedIds } = get();
    return tasks.filter((t) => selectedIds.has(t.id));
  },
}));

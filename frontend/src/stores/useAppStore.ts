import { create } from 'zustand';

export type PageId =
  | 'image-prompt'
  | 'image-reference'
  | 'text-to-video'
  | 'image-to-video-single'
  | 'image-to-video-sef'
  | 'character-sync'
  | 'library'
  | 'dashboard'
  | 'settings';

interface AppState {
  activePage: PageId;
  sidebarOpen: boolean;
  expandedMenus: Record<string, boolean>;
  setActivePage: (page: PageId) => void;
  toggleSidebar: () => void;
  toggleMenu: (id: string) => void;
}

export const useAppStore = create<AppState>((set) => ({
  activePage: 'text-to-video',
  sidebarOpen: true,
  expandedMenus: { 'ai-image': true, 'image-to-video': true },

  setActivePage: (page) => set({ activePage: page }),

  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),

  toggleMenu: (id) =>
    set((state) => ({
      expandedMenus: {
        ...state.expandedMenus,
        [id]: !state.expandedMenus[id],
      },
    })),
}));

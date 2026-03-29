import { create } from 'zustand';
import { LaunchBrowser, CloseBrowser, CheckConnection } from '../../wailsjs/go/main/App';
import { callBinding } from '../lib/wails';

export type ConnectionStatus = 'disconnected' | 'connecting' | 'connected';

interface BrowserState {
  connectionStatus: ConnectionStatus;
  setConnectionStatus: (status: ConnectionStatus) => void;
  launch: () => Promise<void>;
  close: () => Promise<void>;
  checkConnection: () => Promise<string>;
}

export const useBrowserStore = create<BrowserState>((set) => ({
  connectionStatus: 'disconnected',
  setConnectionStatus: (status) => set({ connectionStatus: status }),

  launch: async () => {
    try {
      set({ connectionStatus: 'connecting' });
      await callBinding(() => LaunchBrowser(), undefined as void);
      set({ connectionStatus: 'connected' });
    } catch (e) {
      set({ connectionStatus: 'disconnected' });
      console.warn('[Browser] Failed to launch:', e);
      throw e;
    }
  },

  close: async () => {
    try {
      await callBinding(() => CloseBrowser(), undefined as void);
      set({ connectionStatus: 'disconnected' });
    } catch (e) {
      console.warn('[Browser] Failed to close:', e);
      throw e;
    }
  },

  checkConnection: async () => {
    try {
      const result = await callBinding(() => CheckConnection(), 'disconnected');
      const status: ConnectionStatus =
        result === 'connected' ? 'connected' :
        result === 'connecting' ? 'connecting' : 'disconnected';
      set({ connectionStatus: status });
      return result;
    } catch (e) {
      set({ connectionStatus: 'disconnected' });
      console.warn('[Browser] Failed to check connection:', e);
      throw e;
    }
  },
}));

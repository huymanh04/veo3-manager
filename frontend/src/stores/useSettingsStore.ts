import { create } from 'zustand';
import { GetSettings, SaveSettings } from '../../wailsjs/go/main/App';
import { callBinding } from '../lib/wails';

const defaultSettings: Record<string, string> = {
  chrome_path: '',
  cdp_port: '9222',
  profile_path: '',
  gmail_email: '',
  gmail_password: '',
  threads: '1',
  delay: '2',
  retry: '3',
  timeout: '300',
  clear_cache: 'false',
  captcha_service: 'capsolver',
  captcha_api_key: '',
  captcha_retry: '3',
  captcha_timeout: '120',
  captcha_fallback: 'true',
  captcha_notify: 'true',
  gemini_api_key: '',
  model_video: 'veo-2',
  model_image: 'imagen-3',
  resolution: '1080p',
  aspect_ratio: '16:9',
  output_path: '',
};

interface SettingsState {
  settings: Record<string, string>;
  loaded: boolean;
  setSettings: (map: Record<string, string>) => void;
  setSetting: (key: string, value: string) => void;
  getSetting: (key: string, defaultValue?: string) => string;
  loadSettings: () => Promise<void>;
  saveAllSettings: () => Promise<void>;
}

export const useSettingsStore = create<SettingsState>((set, get) => ({
  settings: { ...defaultSettings },
  loaded: false,

  setSettings: (map) => set({ settings: { ...defaultSettings, ...map }, loaded: true }),

  setSetting: (key, value) =>
    set((state) => ({ settings: { ...state.settings, [key]: value } })),

  getSetting: (key, defaultValue = '') => {
    const val = get().settings[key];
    return val !== undefined ? val : defaultValue;
  },

  loadSettings: async () => {
    try {
      const result = await callBinding(() => GetSettings(), {});
      if (Object.keys(result).length > 0) {
        get().setSettings(result);
      }
    } catch (e) {
      console.warn('[Settings] Failed to load from backend:', e);
    }
  },

  saveAllSettings: async () => {
    try {
      await callBinding(() => SaveSettings(get().settings), undefined as void);
    } catch (e) {
      console.warn('[Settings] Failed to save to backend:', e);
      throw e;
    }
  },
}));

// Auto-load settings on store creation
useSettingsStore.getState().loadSettings().catch(() => {});

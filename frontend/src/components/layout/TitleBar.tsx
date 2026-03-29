import { useEffect } from 'react';
import { Sparkles, PanelLeft, Minus, Square, X } from 'lucide-react';
import { useAppStore } from '../../stores/useAppStore';
import { useSettingsStore } from '../../stores/useSettingsStore';
import { callBinding } from '../../lib/wails';
import { FindChrome, GetAppInfo } from '../../../wailsjs/go/main/App';

let WindowMinimise: (() => void) | null = null;
let WindowToggleMaximise: (() => void) | null = null;
let Quit: (() => void) | null = null;

// Dynamic import để tránh lỗi khi Wails runtime chưa sẵn sàng
try {
  const wailsRuntime = (window as any).runtime;
  if (wailsRuntime) {
    WindowMinimise = wailsRuntime.WindowMinimise;
    WindowToggleMaximise = wailsRuntime.WindowToggleMaximise;
    Quit = wailsRuntime.Quit;
  }
} catch {
  // dev mode
}

// Fallback: dùng go bindings nếu window.runtime không có
if (!Quit) {
  try {
    // eslint-disable-next-line @typescript-eslint/no-var-requires
    const rt = require('../../../wailsjs/runtime/runtime');
    WindowMinimise = rt.WindowMinimise;
    WindowToggleMaximise = rt.WindowToggleMaximise;
    Quit = rt.Quit;
  } catch {
    // dev mode
  }
}

export default function TitleBar() {
  const { sidebarOpen, toggleSidebar } = useAppStore();
  const { setSetting, getSetting } = useSettingsStore();

  useEffect(() => {
    // Auto-detect Chrome path if empty
    const chromePath = getSetting('chrome_path');
    if (!chromePath) {
      callBinding(() => FindChrome(), '').then((path) => {
        if (path) setSetting('chrome_path', path);
      }).catch(() => {});
    }

    // Get app info
    callBinding(() => GetAppInfo(), {}).then((info) => {
      if (info && Object.keys(info).length > 0) {
        console.log('[AppInfo]', info);
      }
    }).catch(() => {});
  }, []);

  const handleMinimize = () => {
    try { WindowMinimise?.(); } catch { /* dev mode */ }
  };
  const handleMaximize = () => {
    try { WindowToggleMaximise?.(); } catch { /* dev mode */ }
  };
  const handleClose = () => {
    try { Quit?.(); } catch { /* dev mode */ }
  };

  return (
    <div
      style={{
        height: 42,
        background: '#0d1117',
        borderBottom: '1px solid var(--border)',
        display: 'flex',
        alignItems: 'center',
        userSelect: 'none',
      }}
    >
      {/* Toggle sidebar */}
      <button
        onClick={toggleSidebar}
        style={{
          width: 32,
          height: 32,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          background: 'transparent',
          border: 'none',
          cursor: 'pointer',
          color: sidebarOpen ? 'var(--accent)' : 'var(--text-secondary)',
          marginLeft: 8,
          borderRadius: 4,
        }}
        onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg-hover)')}
        onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
      >
        <PanelLeft size={16} />
      </button>

      {/* Logo */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginLeft: 8 }}>
        <Sparkles size={18} style={{ color: 'var(--accent)' }} />
        <span style={{ fontWeight: 700, fontSize: 14, color: 'var(--text-primary)' }}>
          Veo3 Manager
        </span>
      </div>

      {/* Drag region */}
      <div
        style={{
          flex: 1,
          height: '100%',
          // @ts-ignore -- Wails custom CSS property
          '--wails-draggable': 'drag',
        } as React.CSSProperties}
      />

      {/* Window controls */}
      <WindowButton onClick={handleMinimize}>
        <Minus size={12} />
      </WindowButton>
      <WindowButton onClick={handleMaximize}>
        <Square size={12} />
      </WindowButton>
      <WindowButton onClick={handleClose} isClose>
        <X size={12} />
      </WindowButton>
    </div>
  );
}

function WindowButton({
  children,
  onClick,
  isClose,
}: {
  children: React.ReactNode;
  onClick: () => void;
  isClose?: boolean;
}) {
  return (
    <button
      onClick={onClick}
      style={{
        width: 42,
        height: 32,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: 'transparent',
        border: 'none',
        color: 'var(--text-secondary)',
        cursor: 'pointer',
      }}
      onMouseEnter={(e) => {
        if (isClose) {
          e.currentTarget.style.background = '#c42b1c';
          e.currentTarget.style.color = '#ffffff';
        } else {
          e.currentTarget.style.background = 'var(--bg-hover)';
        }
      }}
      onMouseLeave={(e) => {
        e.currentTarget.style.background = 'transparent';
        e.currentTarget.style.color = 'var(--text-secondary)';
      }}
    >
      {children}
    </button>
  );
}

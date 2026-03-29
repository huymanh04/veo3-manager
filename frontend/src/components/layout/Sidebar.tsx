import { useState } from 'react';
import {
  Camera,
  Video,
  Image as ImageIcon,
  Users,
  Library,
  LayoutDashboard,
  Settings,
  FolderOpen,
  Save,
  ChevronRight,
} from 'lucide-react';
import { useAppStore, type PageId } from '../../stores/useAppStore';
import { useBrowserStore } from '../../stores/useBrowserStore';
import { LoadProjectFromFile, SaveProjectToFile } from '../../../wailsjs/go/main/App';
import { callBinding } from '../../lib/wails';

export default function Sidebar() {
  const { sidebarOpen, activePage, expandedMenus, setActivePage, toggleMenu } = useAppStore();
  const { connectionStatus: status } = useBrowserStore();

  const handleOpenProject = async () => {
    try {
      await callBinding(() => LoadProjectFromFile(), null as any);
    } catch (e) {
      console.warn('[Sidebar] Failed to load project:', e);
    }
  };

  const handleSaveProject = async () => {
    try {
      await callBinding(() => SaveProjectToFile(), '');
    } catch (e) {
      console.warn('[Sidebar] Failed to save project:', e);
    }
  };

  return (
    <div
      style={{
        width: sidebarOpen ? 220 : 0,
        opacity: sidebarOpen ? 1 : 0,
        transition: 'width 200ms ease, opacity 200ms ease',
        background: 'var(--bg-panel)',
        borderRight: '1px solid var(--border)',
        overflow: 'hidden',
        display: 'flex',
        flexDirection: 'column',
        flexShrink: 0,
      }}
    >
      <div style={{ flex: 1, overflowY: 'auto', overflowX: 'hidden', padding: '10px 8px' }}>
        {/* Browser status */}
        <BrowserStatus status={status} />

        {/* TAO NOI DUNG */}
        <SectionLabel>TẠO NỘI DUNG</SectionLabel>

        <ExpandableItem
          icon={<Camera size={15} />}
          label="AI Ảnh"
          id="ai-image"
          expanded={!!expandedMenus['ai-image']}
          onToggle={() => toggleMenu('ai-image')}
        >
          <SubItem page="image-prompt" active={activePage === 'image-prompt'} onClick={setActivePage}>
            Từ Prompt
          </SubItem>
          <SubItem page="image-reference" active={activePage === 'image-reference'} onClick={setActivePage}>
            Ảnh Tham Chiếu
          </SubItem>
        </ExpandableItem>

        <MenuItem
          icon={<Video size={15} />}
          label="Chữ thành Video"
          active={activePage === 'text-to-video'}
          onClick={() => setActivePage('text-to-video')}
        />

        <ExpandableItem
          icon={<ImageIcon size={15} />}
          label="Ảnh thành Video"
          id="image-to-video"
          expanded={!!expandedMenus['image-to-video']}
          onToggle={() => toggleMenu('image-to-video')}
        >
          <SubItem page="image-to-video-single" active={activePage === 'image-to-video-single'} onClick={setActivePage}>
            Single Image
          </SubItem>
          <SubItem page="image-to-video-sef" active={activePage === 'image-to-video-sef'} onClick={setActivePage}>
            Start & End Frame
          </SubItem>
        </ExpandableItem>

        <MenuItem
          icon={<Users size={15} />}
          label="Đồng bộ Nhân vật"
          active={activePage === 'character-sync'}
          onClick={() => setActivePage('character-sync')}
        />

        {/* QUAN LY */}
        <SectionLabel style={{ marginTop: 16 }}>QUẢN LÝ</SectionLabel>

        <MenuItem
          icon={<Library size={15} />}
          label="Thư Viện"
          active={activePage === 'library'}
          onClick={() => setActivePage('library')}
        />
        <MenuItem
          icon={<LayoutDashboard size={15} />}
          label="Dashboard"
          active={activePage === 'dashboard'}
          onClick={() => setActivePage('dashboard')}
        />
        <MenuItem
          icon={<Settings size={15} />}
          label="Cài Đặt"
          active={activePage === 'settings'}
          onClick={() => setActivePage('settings')}
        />
      </div>

      {/* Bottom buttons */}
      <div style={{ padding: '8px', display: 'flex', flexDirection: 'column', gap: 6 }}>
        <BottomButton icon={<FolderOpen size={14} />} label="Mở Dự Án" onClick={handleOpenProject} />
        <BottomButton icon={<Save size={14} />} label="Lưu Dự Án" onClick={handleSaveProject} />
      </div>
    </div>
  );
}

function BrowserStatus({ status }: { status: string }) {
  const config = {
    disconnected: { color: 'var(--red)', text: 'Chưa kết nối', pulse: true },
    connecting: { color: 'var(--orange)', text: 'Đang kết nối...', pulse: true },
    connected: { color: 'var(--green)', text: 'Đã kết nối', pulse: false },
  }[status] ?? { color: 'var(--red)', text: 'Chưa kết nối', pulse: true };

  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 8,
        padding: '8px 10px',
        borderBottom: '1px solid var(--border)',
        marginBottom: 8,
        fontSize: 12,
        color: 'var(--text-secondary)',
      }}
    >
      <div
        className={config.pulse ? 'animate-pulse' : undefined}
        style={{
          width: 8,
          height: 8,
          borderRadius: '50%',
          background: config.color,
          flexShrink: 0,
        }}
      />
      {config.text}
    </div>
  );
}

function SectionLabel({ children, style }: { children: React.ReactNode; style?: React.CSSProperties }) {
  return (
    <div
      style={{
        fontSize: 11,
        fontWeight: 600,
        textTransform: 'uppercase',
        color: 'var(--text-muted)',
        padding: '8px 10px 4px',
        letterSpacing: '0.5px',
        ...style,
      }}
    >
      {children}
    </div>
  );
}

function MenuItem({
  icon,
  label,
  active,
  onClick,
}: {
  icon: React.ReactNode;
  label: string;
  active: boolean;
  onClick: () => void;
}) {
  const [hovered, setHovered] = useState(false);

  return (
    <button
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 9,
        width: '100%',
        padding: '7px 10px',
        borderRadius: 6,
        border: 'none',
        cursor: 'pointer',
        fontSize: 13,
        background: active ? 'var(--accent-dim)' : hovered ? 'var(--bg-hover)' : 'transparent',
        color: active ? 'var(--accent)' : hovered ? 'var(--text-primary)' : 'var(--text-secondary)',
        fontWeight: active ? 500 : 400,
        textAlign: 'left',
      }}
    >
      {icon}
      {label}
    </button>
  );
}

function ExpandableItem({
  icon,
  label,
  id,
  expanded,
  onToggle,
  children,
}: {
  icon: React.ReactNode;
  label: string;
  id: string;
  expanded: boolean;
  onToggle: () => void;
  children: React.ReactNode;
}) {
  const [hovered, setHovered] = useState(false);

  return (
    <div>
      <button
        onClick={onToggle}
        onMouseEnter={() => setHovered(true)}
        onMouseLeave={() => setHovered(false)}
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 9,
          width: '100%',
          padding: '7px 10px',
          borderRadius: 6,
          border: 'none',
          cursor: 'pointer',
          fontSize: 13,
          background: hovered ? 'var(--bg-hover)' : 'transparent',
          color: hovered ? 'var(--text-primary)' : 'var(--text-secondary)',
          textAlign: 'left',
        }}
      >
        {icon}
        <span style={{ flex: 1 }}>{label}</span>
        <ChevronRight
          size={12}
          style={{
            transition: 'transform 150ms ease',
            transform: expanded ? 'rotate(90deg)' : 'rotate(0deg)',
            color: 'var(--text-muted)',
          }}
        />
      </button>
      <div
        style={{
          maxHeight: expanded ? 200 : 0,
          overflow: 'hidden',
          transition: 'max-height 150ms ease',
        }}
      >
        {children}
      </div>
    </div>
  );
}

function SubItem({
  children,
  page,
  active,
  onClick,
}: {
  children: React.ReactNode;
  page: PageId;
  active: boolean;
  onClick: (page: PageId) => void;
}) {
  const [hovered, setHovered] = useState(false);

  return (
    <button
      onClick={() => onClick(page)}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'flex',
        alignItems: 'center',
        width: '100%',
        paddingLeft: 32,
        paddingRight: 10,
        paddingTop: 6,
        paddingBottom: 6,
        border: 'none',
        cursor: 'pointer',
        fontSize: 12,
        background: hovered ? 'var(--bg-hover)' : 'transparent',
        color: active ? 'var(--accent)' : hovered ? 'var(--text-primary)' : 'var(--text-secondary)',
        fontWeight: active ? 500 : 400,
        textAlign: 'left',
        borderLeft: `2px solid ${active ? 'var(--accent)' : 'var(--border)'}`,
        borderRadius: 0,
      }}
    >
      {children}
    </button>
  );
}

function BottomButton({ icon, label, onClick }: { icon: React.ReactNode; label: string; onClick?: () => void }) {
  const [hovered, setHovered] = useState(false);

  return (
    <button
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        gap: 8,
        width: '100%',
        padding: 8,
        borderRadius: 6,
        border: `1px solid ${hovered ? 'var(--accent)' : 'var(--border)'}`,
        background: 'var(--bg-card)',
        color: hovered ? 'var(--accent)' : 'var(--text-secondary)',
        cursor: 'pointer',
        fontSize: 12,
      }}
    >
      {icon}
      {label}
    </button>
  );
}

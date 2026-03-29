import React from 'react';
import { Play, Pause, FolderOpen } from 'lucide-react';
import { Button } from '../ui/Button';
import { CustomDropdown } from './CustomDropdown';

interface DropdownConfig {
  label: string;
  value: string;
  options: { value: string; label: string }[];
  onChange: (value: string) => void;
}

interface BottomConfigBarProps {
  dropdowns: DropdownConfig[];
  onStart: () => void;
  onStop: () => void;
  onOpenResults: () => void;
  isRunning: boolean;
  progress: { total: number; completed: number } | null;
}

export const BottomConfigBar: React.FC<BottomConfigBarProps> = ({
  dropdowns,
  onStart,
  onStop,
  onOpenResults,
  isRunning,
  progress,
}) => {
  const pct = progress ? Math.round((progress.completed / progress.total) * 100) : 0;

  return (
    <div style={{ position: 'relative', flexShrink: 0 }}>
      {/* Progress bar */}
      {isRunning && (
        <div style={{ height: 2, background: 'var(--bg-card)', overflow: 'hidden' }}>
          {progress ? (
            <div style={{ height: '100%', width: `${pct}%`, background: 'var(--accent)', transition: 'width 300ms' }} />
          ) : (
            <div
              style={{
                height: '100%',
                width: '40%',
                background: 'var(--accent)',
                animation: 'shimmer 1.5s ease-in-out infinite',
              }}
            />
          )}
        </div>
      )}

      <div
        style={{
          height: 52,
          background: 'var(--bg-panel)',
          borderTop: '1px solid var(--border)',
          padding: '0 16px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
        }}
      >
        {/* Left: dropdowns */}
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          {dropdowns.map((dd, i) => (
            <CustomDropdown key={i} label={dd.label} value={dd.value} options={dd.options} onChange={dd.onChange} />
          ))}
        </div>

        {/* Right: action buttons */}
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          {!isRunning ? (
            <Button
              variant="primary"
              size="md"
              icon={Play}
              onClick={onStart}
              style={{ boxShadow: '0 0 12px var(--accent-glow)' }}
            >
              BẮT ĐẦU CHẠY
            </Button>
          ) : (
            <Button variant="danger" size="md" icon={Pause} onClick={onStop}>
              DỪNG
            </Button>
          )}
          <Button
            variant="outline"
            size="md"
            icon={FolderOpen}
            onClick={onOpenResults}
            style={{}}
            onMouseEnter={(e) => { e.currentTarget.style.borderColor = 'var(--accent)'; e.currentTarget.style.color = 'var(--accent)'; }}
            onMouseLeave={(e) => { e.currentTarget.style.borderColor = 'var(--border)'; e.currentTarget.style.color = 'var(--text-primary)'; }}
          >
            KẾT QUẢ
          </Button>
        </div>
      </div>

      <style>{`@keyframes shimmer { 0% { transform: translateX(-100%); } 100% { transform: translateX(350%); } }`}</style>
    </div>
  );
};

export default BottomConfigBar;

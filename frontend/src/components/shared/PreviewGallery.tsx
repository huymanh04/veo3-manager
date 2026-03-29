import React, { useState } from 'react';
import { ImagePlay, ImageOff, Download } from 'lucide-react';
import type { TaskOutput } from '../../stores/useTaskStore';
import { Button } from '../ui/Button';

function localFileUrl(path: string | undefined): string {
  if (!path) return '';
  // Don't double-prefix if already has /localfile/
  if (path.startsWith('/localfile/')) return path;
  return '/localfile/' + path.replace(/\\/g, '/');
}

interface PreviewGalleryProps {
  outputs: TaskOutput[];
  onDownload: (output: TaskOutput) => void;
}

export const PreviewGallery: React.FC<PreviewGalleryProps> = ({ outputs, onDownload }) => {
  const [activeIndex, setActiveIndex] = useState(0);

  if (outputs.length === 0) {
    return (
      <div
        style={{
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          minHeight: 160,
          gap: 8,
          background: '#090d13',
        }}
      >
        <ImageOff size={28} style={{ color: 'var(--text-muted)', opacity: 0.4 }} />
        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Chọn một task để xem kết quả</span>
      </div>
    );
  }

  const current = outputs[activeIndex] ?? outputs[0];

  return (
    <div>
      {/* Header */}
      <div
        style={{
          padding: '10px 12px',
          borderTop: '1px solid var(--border)',
          borderBottom: '1px solid var(--border-subtle)',
          display: 'flex',
          alignItems: 'center',
          gap: 6,
        }}
      >
        <ImagePlay size={14} style={{ color: 'var(--green)' }} />
        <span style={{ fontSize: 12, fontWeight: 600, color: 'var(--text-primary)', flex: 1 }}>Preview Gallery</span>
        <Button variant="ghost" size="sm" icon={Download} onClick={() => onDownload(current)}>
          Tải
        </Button>
      </div>

      {/* Preview area */}
      <div
        style={{
          background: '#090d13',
          minHeight: 160,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        {current.fileType === 'video' ? (
          <video
            src={localFileUrl(current.filePath)}
            controls
            style={{ maxHeight: 200, maxWidth: '100%', objectFit: 'contain' }}
          />
        ) : (
          <img
            src={localFileUrl(current.filePath)}
            alt=""
            style={{ maxHeight: 200, maxWidth: '100%', objectFit: 'contain' }}
          />
        )}
      </div>

      {/* Thumbnails */}
      {outputs.length > 1 && (
        <div
          style={{
            padding: 8,
            display: 'flex',
            gap: 6,
            overflowX: 'auto',
          }}
        >
          {outputs.map((out, i) => (
            <div
              key={out.id}
              onClick={() => setActiveIndex(i)}
              style={{
                width: 56,
                height: 38,
                borderRadius: 4,
                border: i === activeIndex ? '1.5px solid var(--accent)' : '1.5px solid transparent',
                overflow: 'hidden',
                cursor: 'pointer',
                flexShrink: 0,
                background: 'var(--bg-card)',
                transition: 'border 150ms',
              }}
              onMouseEnter={(e) => {
                if (i !== activeIndex) e.currentTarget.style.borderColor = 'var(--text-secondary)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.borderColor = i === activeIndex ? 'var(--accent)' : 'transparent';
              }}
            >
              {out.thumbnailPath && !out.thumbnailPath.endsWith('.mp4') ? (
                <img
                  src={localFileUrl(out.thumbnailPath)}
                  alt=""
                  style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                />
              ) : out.fileType === 'video' ? (
                <video
                  src={localFileUrl(out.filePath)}
                  muted
                  preload="metadata"
                  style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                  onLoadedData={(e) => { (e.target as HTMLVideoElement).currentTime = 1; }}
                />
              ) : (
                <img
                  src={localFileUrl(out.filePath)}
                  alt=""
                  style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                />
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default PreviewGallery;

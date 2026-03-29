import React, { useRef, useState, useCallback } from 'react';
import { Upload } from 'lucide-react';

interface UploadZoneProps {
  onFiles: (files: File[]) => void;
  accept?: string;
  multiple?: boolean;
  children?: React.ReactNode;
}

export const UploadZone: React.FC<UploadZoneProps> = ({ onFiles, accept = 'image/*', multiple = true, children }) => {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragOver, setDragOver] = useState(false);

  const handleFiles = useCallback(
    (fileList: FileList | null) => {
      if (fileList) onFiles(Array.from(fileList));
    },
    [onFiles]
  );

  return (
    <div
      onClick={() => inputRef.current?.click()}
      onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
      onDragLeave={() => setDragOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDragOver(false);
        handleFiles(e.dataTransfer.files);
      }}
      style={{
        border: `1.5px dashed ${dragOver ? 'var(--accent)' : 'var(--border)'}`,
        borderRadius: 8,
        background: dragOver ? 'var(--accent-dim)' : 'var(--bg-card)',
        padding: 20,
        textAlign: 'center',
        cursor: 'pointer',
        transition: 'border 150ms, background 150ms',
      }}
    >
      <input
        ref={inputRef}
        type="file"
        accept={accept}
        multiple={multiple}
        onChange={(e) => handleFiles(e.target.files)}
        style={{ display: 'none' }}
      />
      {children ?? (
        <>
          <Upload size={24} style={{ color: dragOver ? 'var(--accent)' : 'var(--text-muted)', marginBottom: 6 }} />
          <div style={{ fontSize: 13, color: 'var(--text-secondary)' }}>
            Kéo thả hoặc nhấn để tải file
          </div>
        </>
      )}
    </div>
  );
};

export default UploadZone;

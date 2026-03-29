import React, { useState, useCallback } from 'react';
import { ImagePlus, X, ClipboardPaste } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import { PageHeader } from '../components/shared/PageHeader';
import { ActionBar } from '../components/shared/ActionBar';
import { TaskTable } from '../components/shared/TaskTable';
import { PreviewGallery } from '../components/shared/PreviewGallery';
import { LogPanel } from '../components/shared/LogPanel';
import { BottomConfigBar } from '../components/shared/BottomConfigBar';
import { UploadZone } from '../components/shared/UploadZone';
import { Button } from '../components/ui/Button';
import { Textarea } from '../components/ui/Textarea';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface UploadedImage {
  id: string;
  file: File;
  url: string;
  prompt: string;
}

const sectionHeader: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  letterSpacing: 0.5,
  marginBottom: 8,
};

export default function ImageReference() {
  const [images, setImages] = useState<UploadedImage[]>([]);
  const [bulkText, setBulkText] = useState('');
  const [hoveredId, setHoveredId] = useState<string | null>(null);

  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [ratio, setRatio] = useState('1:1');
  const [model, setModel] = useState('imagen-3');
  const [variants, setVariants] = useState('1');
  const [resolution, setResolution] = useState('1024x1024');
  const [isRunning, setIsRunning] = useState(false);

  const handleFiles = useCallback((files: File[]) => {
    const newImages = files.map((file) => ({
      id: crypto.randomUUID(),
      file,
      url: URL.createObjectURL(file),
      prompt: '',
    }));
    setImages((prev) => [...prev, ...newImages]);
  }, []);

  const removeImage = useCallback((id: string) => {
    setImages((prev) => {
      const img = prev.find((i) => i.id === id);
      if (img) URL.revokeObjectURL(img.url);
      return prev.filter((i) => i.id !== id);
    });
  }, []);

  const updatePrompt = useCallback((id: string, prompt: string) => {
    setImages((prev) => prev.map((i) => (i.id === id ? { ...i, prompt } : i)));
  }, []);

  const assignBulkPrompts = useCallback(() => {
    const lines = bulkText.split('\n').filter((l) => l.trim());
    setImages((prev) =>
      prev.map((img, idx) => ({
        ...img,
        prompt: idx < lines.length ? lines[idx].trim() : img.prompt,
      }))
    );
    setBulkText('');
  }, [bulkText]);

  const toggleSelect = useCallback((id: number) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      next.has(id) ? next.delete(id) : next.add(id);
      return next;
    });
  }, []);

  const selectAll = useCallback(() => {
    if (selectedIds.size === tasks.length) setSelectedIds(new Set());
    else setSelectedIds(new Set(tasks.map((t) => t.id)));
  }, [selectedIds.size, tasks]);

  const previewOutputs: TaskOutput[] = tasks.find((t) => t.id === previewTaskId)?.outputs ?? [];

  const dropdowns = [
    { label: 'Tỷ lệ', value: ratio, options: ['1:1', '16:9', '9:16', '4:3', '3:4'].map((v) => ({ value: v, label: v })), onChange: setRatio },
    { label: 'Model Ảnh', value: model, options: [{ value: 'imagen-3', label: 'Imagen 3' }, { value: 'imagen-2', label: 'Imagen 2' }], onChange: setModel },
    { label: 'Số biến thể', value: variants, options: ['1', '2', '3', '4'].map((v) => ({ value: v, label: v })), onChange: setVariants },
    { label: 'Độ phân giải', value: resolution, options: [{ value: '1024x1024', label: '1024x1024' }, { value: '512x512', label: '512x512' }], onChange: setResolution },
  ];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', padding: 12, gap: 10, overflow: 'auto' }}>
      <UploadZone onFiles={handleFiles} accept="image/*" multiple>
        <span>Kéo thả ảnh tham chiếu vào đây</span>
      </UploadZone>

      {images.length > 0 && (
        <>
          <div style={sectionHeader}>ẢNH ĐÃ TẢI ({images.length})</div>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 8 }}>
            {images.map((img) => (
              <div
                key={img.id}
                style={{ position: 'relative' }}
                onMouseEnter={() => setHoveredId(img.id)}
                onMouseLeave={() => setHoveredId(null)}
              >
                <img
                  src={img.url}
                  alt=""
                  style={{
                    width: '100%',
                    aspectRatio: '1',
                    objectFit: 'cover',
                    borderRadius: 6,
                    border: hoveredId === img.id ? '2px solid var(--accent)' : '2px solid transparent',
                    display: 'block',
                  }}
                />
                {hoveredId === img.id && (
                  <button
                    onClick={() => removeImage(img.id)}
                    style={{
                      position: 'absolute',
                      top: 4,
                      right: 4,
                      width: 22,
                      height: 22,
                      borderRadius: '50%',
                      background: 'var(--red)',
                      color: '#fff',
                      border: 'none',
                      cursor: 'pointer',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      padding: 0,
                    }}
                  >
                    <X size={12} />
                  </button>
                )}
              </div>
            ))}
          </div>

          <div style={sectionHeader}>PROMPT CHO TỪNG ẢNH</div>
          {images.map((img, idx) => (
            <div key={img.id} style={{ display: 'flex', gap: 8, alignItems: 'start' }}>
              <img src={img.url} alt="" style={{ width: 40, height: 40, borderRadius: 4, objectFit: 'cover', flexShrink: 0 }} />
              <Textarea
                value={img.prompt}
                onChange={(e) => updatePrompt(img.id, e.target.value)}
                placeholder={`Prompt cho ảnh ${idx + 1}...`}
                style={{ minHeight: 60, flex: 1 }}
              />
            </div>
          ))}

          <div style={{ borderTop: '1px solid var(--border)', paddingTop: 10 }}>
            <div style={sectionHeader}>DÁN PROMPT HÀNG LOẠT</div>
            <Textarea
              value={bulkText}
              onChange={(e) => setBulkText(e.target.value)}
              placeholder="Mỗi dòng tương ứng một ảnh..."
              style={{ minHeight: 80 }}
            />
            <div style={{ marginTop: 8 }}>
              <Button variant="outline" size="sm" icon={ClipboardPaste} onClick={assignBulkPrompts}>
                Dán prompt hàng loạt
              </Button>
            </div>
          </div>
        </>
      )}
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={selectAll}
        onRetry={() => {}}
        onDelete={() => { setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}}
        onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length}
        hasSelection={selectedIds.size > 0}
        hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflow: 'auto' }}>
        <TaskTable
          tasks={tasks}
          selectedIds={selectedIds}
          onToggleSelect={toggleSelect}
          onSelectAll={selectAll}
          onPreview={setPreviewTaskId}
          onRetry={() => {}}
          onDelete={(id) => { setTasks((p) => p.filter((t) => t.id !== id)); setSelectedIds((p) => { const n = new Set(p); n.delete(id); return n; }); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel />
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={ImagePlus} title="AI Ảnh — Ảnh Tham Chiếu" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={35} minLeftPx={280} minRightPx={400} />
      </div>
      <BottomConfigBar
        dropdowns={dropdowns}
        onStart={() => setIsRunning(true)}
        onStop={() => setIsRunning(false)}
        onOpenResults={() => {}}
        isRunning={isRunning}
        progress={isRunning ? { total: tasks.length, completed: tasks.filter((t) => t.status === 'success').length } : null}
      />
    </div>
  );
}

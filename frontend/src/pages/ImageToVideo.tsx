import React, { useState, useCallback, useMemo, useEffect, useRef } from 'react';
import { ImagePlay, X, ClipboardPaste, GripVertical } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import { PageHeader } from '../components/shared/PageHeader';
import { ActionBar } from '../components/shared/ActionBar';
import { TaskTable } from '../components/shared/TaskTable';
import { PreviewGallery } from '../components/shared/PreviewGallery';
import { LogPanel } from '../components/shared/LogPanel';
import { BottomConfigBar } from '../components/shared/BottomConfigBar';
import { UploadZone } from '../components/shared/UploadZone';
import { Textarea } from '../components/ui/Textarea';
import { Button } from '../components/ui/Button';
import { toast } from 'sonner';
import { callBinding } from '../lib/wails';
import { useLogStore } from '../stores/useLogStore';
import { CreateProject, CreateTasks, GenerateImageToVideo, OpenOutputFolder, GetTasks, DeleteTasks, SelectMultipleFiles } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface UploadedImage {
  id: string;
  file: File;
  url: string;
  path?: string; // absolute path for backend
  prompt: string; // prompt riêng cho mỗi ảnh
}

const sectionHeader: React.CSSProperties = {
  fontSize: 11,
  fontWeight: 600,
  textTransform: 'uppercase',
  letterSpacing: 0.5,
  color: 'var(--text-muted)',
  marginBottom: 10,
};

export default function ImageToVideo() {
  const [images, setImages] = useState<UploadedImage[]>([]);
  const [bulkPrompt, setBulkPrompt] = useState('');
  const [dragIdx, setDragIdx] = useState<number | null>(null);
  const [isRunning, setIsRunning] = useState(false);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [duration, setDuration] = useState('8s');
  const [resolution, setResolution] = useState('720p');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [model, setModel] = useState('veo-3.1-fast');

  // Load tasks from DB
  useEffect(() => {
    (async () => {
      try {
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'image_to_video').map((t: any) => ({
            id: t.id ?? t.ID,
            projectId: t.project_id ?? t.ProjectID ?? 0,
            type: t.type ?? t.Type ?? 'image_to_video',
            prompt: t.prompt ?? t.Prompt ?? '',
            status: (t.status ?? t.Status ?? 'pending') as any,
            model: t.model ?? t.Model ?? '',
            configJson: t.config_json ?? t.ConfigJSON ?? '{}',
            retryCount: 0,
            createdAt: t.created_at ?? t.CreatedAt ?? '',
            updatedAt: t.updated_at ?? t.UpdatedAt ?? '',
            outputs: ((t.outputs ?? t.Outputs) || []).map((o: any) => ({
              id: o.id ?? o.ID ?? 0,
              filePath: '/localfile/' + (o.file_path ?? o.FilePath ?? '').replace(/\\/g, '/'),
              fileType: o.file_type ?? o.FileType ?? 'video',
              thumbnailPath: '/localfile/' + (o.file_path ?? o.FilePath ?? '').replace(/\\/g, '/'),
            })),
          }));
          setTasks(loaded);
        }
      } catch { /* ignore */ }
    })();
  }, []);

  const handleFiles = useCallback((files: File[]) => {
    const newImages = files
      .filter((f) => f.type.startsWith('image/'))
      .map((f) => ({ id: crypto.randomUUID(), file: f, url: URL.createObjectURL(f), prompt: '' }));
    setImages((prev) => [...prev, ...newImages]);
  }, []);

  // Chọn ảnh qua Wails file dialog (có absolute path cho backend)
  const handleSelectImages = useCallback(async () => {
    try {
      const paths = await callBinding(() => SelectMultipleFiles('Chọn ảnh'), [] as string[]);
      if (paths && paths.length > 0) {
        const newImages = paths.map((p: string) => ({
          id: crypto.randomUUID(),
          file: new File([], p.split(/[\\/]/).pop() || 'image'),
          url: '/localfile/' + p.replace(/\\/g, '/'),
          path: p,
          prompt: '',
        }));
        setImages((prev) => [...prev, ...newImages]);
      }
    } catch { /* ignore */ }
  }, []);

  const removeImage = useCallback((id: string) => {
    setImages((prev) => {
      const img = prev.find((i) => i.id === id);
      if (img) URL.revokeObjectURL(img.url);
      return prev.filter((i) => i.id !== id);
    });
  }, []);

  const handleDragStart = (idx: number) => setDragIdx(idx);
  const handleDragOver = (e: React.DragEvent, idx: number) => {
    e.preventDefault();
    if (dragIdx === null || dragIdx === idx) return;
    setImages((prev) => {
      const copy = [...prev];
      const [item] = copy.splice(dragIdx, 1);
      copy.splice(idx, 0, item);
      return copy;
    });
    setDragIdx(idx);
  };
  const handleDragEnd = () => setDragIdx(null);

  const updateImagePrompt = useCallback((id: string, prompt: string) => {
    setImages((prev) => prev.map((img) => img.id === id ? { ...img, prompt } : img));
  }, []);

  const applyBulkPrompt = useCallback(() => {
    if (!bulkPrompt.trim()) return;
    setImages((prev) => prev.map((img) => ({ ...img, prompt: img.prompt || bulkPrompt.trim() })));
    toast.success('Đã áp dụng prompt cho các ảnh chưa có prompt');
  }, [bulkPrompt]);

  const handleStart = async () => {
    if (images.length === 0) {
      toast.error('Chưa chọn ảnh — bấm "Chọn ảnh từ máy tính"');
      return;
    }
    if (images.some(img => !img.path)) {
      toast.error('Ảnh phải chọn từ nút "Chọn ảnh từ máy tính" (không kéo thả)');
      return;
    }
    const imagesWithPrompt = images.filter(img => img.prompt.trim());
    if (imagesWithPrompt.length === 0) {
      toast.error('Chưa nhập prompt cho ảnh nào');
      return;
    }
    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${imagesWithPrompt.length} video từ ảnh...`);

    try {
      const project = await callBinding(
        () => CreateProject('Image to Video', 'image_to_video', JSON.stringify({ model, aspectRatio, duration })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      const taskInputs = imagesWithPrompt.map((img) => ({
        type: 'image_to_video',
        prompt: img.prompt,
        model,
        configJson: JSON.stringify({ aspectRatio, duration, model, imagePath: img.path }),
      }));

      const dbTasks = await callBinding(() => CreateTasks(project.id, taskInputs), [] as any[]);
      const newTasks: Task[] = (dbTasks || []).map((t: any) => ({
        id: t.id, projectId: t.project_id, type: t.type, prompt: t.prompt,
        status: 'pending' as const, model: t.model, configJson: t.config_json,
        retryCount: 0, createdAt: t.created_at, updatedAt: t.updated_at, outputs: [],
      }));
      setTasks((prev) => [...newTasks, ...prev]);

      for (let i = 0; i < newTasks.length; i++) {
        const task = newTasks[i];
        setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'running' as const } : t));
        try {
          const imgPath = imagesWithPrompt[i]?.path || '';
          const result = await callBinding(
            () => GenerateImageToVideo(imgPath, task.prompt, task.id, duration, aspectRatio, model, resolution, ''),
            null as any
          );
          const filePaths: string[] = (result as any)?.filePaths || [];
          const taskOutputs = filePaths.map((fp: string, idx: number) => ({
            id: Date.now() + idx,
            filePath: '/localfile/' + fp.replace(/\\/g, '/'),
            fileType: 'video' as const,
            thumbnailPath: '/localfile/' + fp.replace(/\\/g, '/'),
          }));
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'success' as const, outputs: taskOutputs } : t));
          toast.success(`Video ${i + 1} hoàn thành!`);
        } catch (e) {
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'error' as const } : t));
          toast.error(`Video ${i + 1} lỗi: ${e instanceof Error ? e.message : String(e)}`);
        }
      }
      toast.success('Xong!');
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
    } finally {
      setIsRunning(false);
    }
  };

  const previewOutputs: TaskOutput[] = tasks.find((t) => t.id === previewTaskId)?.outputs ?? [];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
        <div style={sectionHeader}>BƯỚC 1 — CHỌN ẢNH (mỗi ảnh = 1 video)</div>
        <Button variant="primary" size="sm" onClick={handleSelectImages} style={{ marginBottom: 8, width: '100%', justifyContent: 'center' }}>
          Chọn ảnh từ máy tính
        </Button>
        {images.length > 0 && (
          <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 8 }}>
            Đã chọn {images.length} ảnh — nhập prompt bên cạnh mỗi ảnh
          </div>
        )}

        {images.length > 0 && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 12 }}>
            {images.map((img, i) => (
              <div
                key={img.id}
                draggable
                onDragStart={() => handleDragStart(i)}
                onDragOver={(e) => handleDragOver(e, i)}
                onDragEnd={handleDragEnd}
                style={{
                  display: 'flex', gap: 10, padding: 8, borderRadius: 8,
                  border: dragIdx === i ? '2px solid var(--accent)' : '1px solid var(--border)',
                  background: 'var(--bg-panel)',
                }}
              >
                {/* Thumbnail */}
                <div style={{ position: 'relative', width: 100, height: 75, flexShrink: 0, borderRadius: 6, overflow: 'hidden', background: 'var(--bg-card)', cursor: 'grab' }}>
                  <img src={img.path ? '/localfile/' + img.path.replace(/\\/g, '/') : img.url} alt={`Upload ${i + 1}`} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  <span style={{ position: 'absolute', top: 3, left: 3, background: 'rgba(0,0,0,0.7)', color: '#fff', fontSize: 10, fontWeight: 600, padding: '1px 5px', borderRadius: 3 }}>{i + 1}</span>
                </div>
                {/* Prompt input */}
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <textarea
                    value={img.prompt}
                    onChange={(e) => updateImagePrompt(img.id, e.target.value)}
                    placeholder={`Prompt cho ảnh ${i + 1}...`}
                    style={{
                      flex: 1, minHeight: 50, resize: 'vertical', padding: '6px 8px', fontSize: 12,
                      background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 4,
                      color: 'var(--text-primary)', fontFamily: 'inherit', outline: 'none',
                    }}
                    onFocus={(e) => { e.target.style.borderColor = 'var(--accent)'; }}
                    onBlur={(e) => { e.target.style.borderColor = 'var(--border)'; }}
                  />
                </div>
                {/* Delete button */}
                <button onClick={(e) => { e.stopPropagation(); removeImage(img.id); }} style={{ alignSelf: 'flex-start', width: 24, height: 24, borderRadius: 4, background: 'transparent', border: '1px solid var(--border)', color: 'var(--text-muted)', cursor: 'pointer', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 0, flexShrink: 0 }}>
                  <X size={12} />
                </button>
              </div>
            ))}
          </div>
        )}

        {/* Bulk prompt */}
        {images.length > 0 && (
          <div style={{ marginTop: 16, padding: 10, background: 'var(--bg-card)', borderRadius: 6, border: '1px solid var(--border-subtle)' }}>
            <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 6 }}>Áp dụng prompt chung (cho ảnh chưa có prompt)</div>
            <div style={{ display: 'flex', gap: 8 }}>
              <input
                value={bulkPrompt}
                onChange={(e) => setBulkPrompt(e.target.value)}
                placeholder="Prompt chung cho tất cả ảnh..."
                style={{ flex: 1, padding: '6px 8px', fontSize: 12, background: 'var(--bg-app)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', outline: 'none' }}
              />
              <Button variant="outline" size="sm" onClick={applyBulkPrompt}>Áp dụng</Button>
            </div>
          </div>
        )}
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={() => selectedIds.size === tasks.length ? setSelectedIds(new Set()) : setSelectedIds(new Set(tasks.map((t) => t.id)))}
        onRetry={() => {}}
        onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).then(() => { toast.success('Đã xóa'); }).catch((e) => { toast.error('Lỗi xóa: ' + e); }); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}}
        onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length}
        hasSelection={selectedIds.size > 0}
        hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflowY: 'auto' }}>
        <TaskTable
          tasks={tasks} selectedIds={selectedIds}
          onToggleSelect={(id) => setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; })}
          onSelectAll={() => selectedIds.size === tasks.length ? setSelectedIds(new Set()) : setSelectedIds(new Set(tasks.map((t) => t.id)))}
          onPreview={setPreviewTaskId}
          onRetry={() => {}}
          onDelete={(id) => { DeleteTasks([id]).then(() => { toast.success('Đã xóa'); }).catch((e) => { toast.error('Lỗi xóa: ' + e); }); setTasks((p) => p.filter((t) => t.id !== id)); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel taskIds={tasks.map(t => t.id)} />
    </div>
  );

  const dropdowns = [
    { label: 'Khung hình', value: aspectRatio, options: [{ value: '16:9', label: '16:9 (Ngang)' }, { value: '9:16', label: '9:16 (Dọc)' }], onChange: setAspectRatio },
    { label: 'Thời lượng', value: duration, options: [{ value: '4s', label: '4 giây' }, { value: '6s', label: '6 giây' }, { value: '8s', label: '8 giây' }], onChange: setDuration },
    { label: 'Phân giải', value: resolution, options: [{ value: '720p', label: '720p' }, { value: '1080p', label: '1080p' }, { value: '4k', label: '4K' }], onChange: setResolution },
    { label: 'Số lượng', value: 'x1', options: [{ value: 'x1', label: 'x1' }, { value: 'x2', label: 'x2' }, { value: 'x3', label: 'x3' }, { value: 'x4', label: 'x4' }], onChange: () => {} },
    { label: 'Model', value: model, options: [{ value: 'veo-3.1-fast', label: 'Veo 3.1 - Fast' }, { value: 'veo-3.1-fast-lp', label: 'Veo 3.1 - Fast [Lower Priority]' }, { value: 'veo-3.1-quality', label: 'Veo 3.1 - Quality' }], onChange: setModel },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <PageHeader icon={ImagePlay} title="Ảnh thành Video — Single Image" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={42} />
      </div>
      <BottomConfigBar
        dropdowns={dropdowns}
        onStart={handleStart}
        onStop={() => { setIsRunning(false); toast.info('Đã dừng'); }}
        onOpenResults={() => { callBinding(() => OpenOutputFolder(), undefined as void); }}
        isRunning={isRunning}
        progress={isRunning ? { total: tasks.length, completed: tasks.filter((t) => t.status === 'success').length } : null}
      />
    </div>
  );
}

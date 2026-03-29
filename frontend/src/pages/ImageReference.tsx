import React, { useState, useCallback, useEffect } from 'react';
import { ImageIcon, X } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import { PageHeader } from '../components/shared/PageHeader';
import { ActionBar } from '../components/shared/ActionBar';
import { TaskTable } from '../components/shared/TaskTable';
import { PreviewGallery } from '../components/shared/PreviewGallery';
import { LogPanel } from '../components/shared/LogPanel';
import { BottomConfigBar } from '../components/shared/BottomConfigBar';
import { Button } from '../components/ui/Button';
import { toast } from 'sonner';
import { callBinding } from '../lib/wails';
import { CreateProject, CreateTasks, GenerateImage, OpenOutputFolder, GetTasks, DeleteTasks, SelectMultipleFiles } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface RefImage {
  id: string;
  path: string;
  name: string;
  prompt: string;
}

export default function ImageReference() {
  const [images, setImages] = useState<RefImage[]>([]);
  const [bulkPrompt, setBulkPrompt] = useState('');
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);
  const [isRunning, setIsRunning] = useState(false);

  const [ratio, setRatio] = useState('1:1');
  const [imageCount, setImageCount] = useState('x1');
  const [model, setModel] = useState('nano-banana-pro');

  useEffect(() => {
    (async () => {
      try {
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'image_reference').map((t: any) => ({
            id: t.id ?? t.ID, projectId: t.project_id ?? 0,
            type: t.type ?? t.Type, prompt: t.prompt ?? '',
            status: (t.status ?? 'pending') as any, model: t.model ?? '', configJson: t.config_json ?? '{}',
            retryCount: 0, createdAt: t.created_at ?? '', updatedAt: t.updated_at ?? '',
            outputs: ((t.outputs ?? t.Outputs) || []).map((o: any) => ({
              id: o.id ?? 0,
              filePath: '/localfile/' + (o.file_path ?? '').replace(/\\/g, '/'),
              fileType: o.file_type ?? 'image',
              thumbnailPath: '/localfile/' + (o.file_path ?? '').replace(/\\/g, '/'),
            })),
          }));
          setTasks(loaded);
        }
      } catch { /* ignore */ }
    })();
  }, []);

  const handleSelectImages = useCallback(async () => {
    try {
      const paths = await callBinding(() => SelectMultipleFiles('Chọn ảnh tham chiếu'), [] as string[]);
      if (paths && paths.length > 0) {
        const newImgs = paths.map((p: string) => ({
          id: crypto.randomUUID(),
          path: p,
          name: p.split(/[\\/]/).pop() || '',
          prompt: '',
        }));
        setImages((prev) => [...prev, ...newImgs]);
      }
    } catch { /* ignore */ }
  }, []);

  const updatePrompt = useCallback((id: string, prompt: string) => {
    setImages((prev) => prev.map((img) => img.id === id ? { ...img, prompt } : img));
  }, []);

  const removeImage = useCallback((id: string) => {
    setImages((prev) => prev.filter((img) => img.id !== id));
  }, []);

  const applyBulkPrompt = useCallback(() => {
    if (!bulkPrompt.trim()) return;
    setImages((prev) => prev.map((img) => ({ ...img, prompt: img.prompt || bulkPrompt.trim() })));
    toast.success('Đã áp dụng prompt chung');
  }, [bulkPrompt]);

  const handleStart = async () => {
    const validImages = images.filter((img) => img.prompt.trim());
    if (validImages.length === 0) {
      toast.error('Cần ít nhất 1 ảnh + prompt');
      return;
    }
    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${validImages.length} ảnh từ tham chiếu...`);

    try {
      const project = await callBinding(
        () => CreateProject('Image Reference', 'image_reference', JSON.stringify({ ratio, imageCount })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      const taskInputs = validImages.map((img) => ({
        type: 'image_reference', prompt: img.prompt, model: 'nano-banana-2',
        configJson: JSON.stringify({ aspectRatio: ratio, imageCount, refImagePath: img.path }),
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
          const refPath = validImages[i]?.path || '';
          const result = await callBinding(
            () => GenerateImage(task.prompt, task.id, ratio, imageCount, model, refPath),
            null as any
          );
          const filePaths: string[] = (result as any)?.paths || (result as any)?.filePaths || [];
          const taskOutputs = filePaths.map((fp: string, idx: number) => ({
            id: Date.now() + idx,
            filePath: '/localfile/' + fp.replace(/\\/g, '/'),
            fileType: 'image' as const,
            thumbnailPath: '/localfile/' + fp.replace(/\\/g, '/'),
          }));
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'success' as const, outputs: taskOutputs } : t));
          toast.success(`Ảnh ${i + 1} hoàn thành!`);
        } catch (e) {
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'error' as const } : t));
          toast.error(`Ảnh ${i + 1} lỗi: ${e instanceof Error ? e.message : String(e)}`);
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

  const dropdowns = [
    { label: 'Tỷ lệ', value: ratio, options: [
      { value: '16:9', label: '16:9 (Ngang)' }, { value: '4:3', label: '4:3' },
      { value: '1:1', label: '1:1 (Vuông)' }, { value: '3:4', label: '3:4' },
      { value: '9:16', label: '9:16 (Dọc)' },
    ], onChange: setRatio },
    { label: 'Số lượng', value: imageCount, options: [
      { value: 'x1', label: 'x1' }, { value: 'x2', label: 'x2' },
      { value: 'x3', label: 'x3' }, { value: 'x4', label: 'x4' },
    ], onChange: setImageCount },
    { label: 'Model', value: model, options: [
      { value: 'nano-banana-pro', label: 'Nano Banana Pro' },
      { value: 'nano-banana-2', label: 'Nano Banana 2' },
      { value: 'imagen-4', label: 'Imagen 4' },
    ], onChange: setImageCount },
  ];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
        <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--text-muted)', fontWeight: 600, letterSpacing: 0.5, marginBottom: 10 }}>
          ẢNH THAM CHIẾU + PROMPT
        </div>
        <Button variant="primary" size="sm" onClick={handleSelectImages} style={{ marginBottom: 12, width: '100%', justifyContent: 'center' }}>
          Chọn ảnh tham chiếu
        </Button>

        {images.map((img) => (
          <div key={img.id} style={{ display: 'flex', gap: 10, padding: 8, marginBottom: 10, background: 'var(--bg-panel)', border: '1px solid var(--border)', borderRadius: 8 }}>
            <div style={{ width: 80, height: 80, flexShrink: 0, borderRadius: 6, overflow: 'hidden', background: 'var(--bg-card)' }}>
              <img src={'/localfile/' + img.path.replace(/\\/g, '/')} alt={img.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
            </div>
            <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 4 }}>
              <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>{img.name}</span>
              <textarea
                value={img.prompt}
                onChange={(e) => updatePrompt(img.id, e.target.value)}
                placeholder="Mô tả ảnh muốn tạo dựa trên tham chiếu..."
                style={{ flex: 1, minHeight: 45, resize: 'vertical', padding: '6px 8px', fontSize: 12, background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', fontFamily: 'inherit', outline: 'none' }}
              />
            </div>
            <button onClick={() => removeImage(img.id)} style={{ alignSelf: 'flex-start', background: 'transparent', border: 'none', color: 'var(--text-muted)', cursor: 'pointer', padding: 2 }}>
              <X size={14} />
            </button>
          </div>
        ))}

        {images.length > 0 && (
          <div style={{ marginTop: 8, padding: 10, background: 'var(--bg-card)', borderRadius: 6, border: '1px solid var(--border-subtle)' }}>
            <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 6 }}>Prompt chung</div>
            <div style={{ display: 'flex', gap: 8 }}>
              <input value={bulkPrompt} onChange={(e) => setBulkPrompt(e.target.value)} placeholder="Áp dụng cho ảnh chưa có prompt..." style={{ flex: 1, padding: '6px 8px', fontSize: 12, background: 'var(--bg-app)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', outline: 'none' }} />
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
        onSelectAll={() => setSelectedIds(selectedIds.size === tasks.length ? new Set() : new Set(tasks.map((t) => t.id)))}
        onRetry={() => {}} onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).then(() => toast.success('Đã xóa')).catch(() => {}); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}} onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length} hasSelection={selectedIds.size > 0} hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflowY: 'auto' }}>
        <TaskTable tasks={tasks} selectedIds={selectedIds}
          onToggleSelect={(id) => setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; })}
          onSelectAll={() => setSelectedIds(selectedIds.size === tasks.length ? new Set() : new Set(tasks.map((t) => t.id)))}
          onPreview={setPreviewTaskId} onRetry={() => {}}
          onDelete={(id) => { DeleteTasks([id]).then(() => toast.success('Đã xóa')).catch(() => {}); setTasks((p) => p.filter((t) => t.id !== id)); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel taskIds={tasks.map(t => t.id)} />
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={ImageIcon} title="AI Ảnh — Ảnh Tham Chiếu" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={40} />
      </div>
      <BottomConfigBar
        dropdowns={dropdowns}
        onStart={handleStart} onStop={() => { setIsRunning(false); toast.info('Đã dừng'); }}
        onOpenResults={() => { callBinding(() => OpenOutputFolder(), undefined as void); }}
        isRunning={isRunning}
        progress={isRunning ? { total: tasks.length, completed: tasks.filter((t) => t.status === 'success').length } : null}
      />
    </div>
  );
}

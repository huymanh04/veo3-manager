import React, { useState, useCallback, useMemo, useEffect } from 'react';
import { Layers, X, ClipboardPaste, GripVertical } from 'lucide-react';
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
import { CreateProject, CreateTasks, GenerateVideo, OpenOutputFolder, GetTasks, DeleteTasks } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface UploadedImage {
  id: string;
  file: File;
  url: string;
}

const sectionHeader: React.CSSProperties = {
  fontSize: 11, fontWeight: 600, textTransform: 'uppercase',
  letterSpacing: 0.5, color: 'var(--text-muted)', marginBottom: 10,
};

const thumbGrid: React.CSSProperties = {
  display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 8, marginTop: 12,
};

function ImageThumbGrid({ images, onRemove, dragIdx, onDragStart, onDragOver, onDragEnd }: {
  images: UploadedImage[]; onRemove: (id: string) => void; dragIdx: number | null;
  onDragStart: (i: number) => void; onDragOver: (e: React.DragEvent, i: number) => void; onDragEnd: () => void;
}) {
  if (images.length === 0) return null;
  return (
    <div style={thumbGrid}>
      {images.map((img, i) => (
        <div key={img.id} draggable onDragStart={() => onDragStart(i)} onDragOver={(e) => onDragOver(e, i)} onDragEnd={onDragEnd}
          style={{ position: 'relative', aspectRatio: '16/9', borderRadius: 6, border: dragIdx === i ? '2px solid var(--accent)' : '2px solid var(--border)', overflow: 'hidden', cursor: 'grab', background: 'var(--bg-card)' }}>
          <img src={img.url} alt={`Frame ${i + 1}`} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
          <span style={{ position: 'absolute', top: 4, left: 4, background: 'rgba(0,0,0,0.7)', color: '#fff', fontSize: 10, fontWeight: 600, padding: '2px 6px', borderRadius: 4 }}>{i + 1}</span>
          <GripVertical size={14} style={{ position: 'absolute', bottom: 4, left: 4, color: 'rgba(255,255,255,0.6)' }} />
          <button onClick={(e) => { e.stopPropagation(); onRemove(img.id); }} style={{ position: 'absolute', top: 4, right: 4, width: 20, height: 20, borderRadius: 4, background: 'rgba(0,0,0,0.7)', border: 'none', color: '#fff', cursor: 'pointer', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 0 }}>
            <X size={12} />
          </button>
        </div>
      ))}
    </div>
  );
}

export default function StartEndFrame() {
  const [startImages, setStartImages] = useState<UploadedImage[]>([]);
  const [endImages, setEndImages] = useState<UploadedImage[]>([]);
  const [prompts, setPrompts] = useState('');
  const [startDragIdx, setStartDragIdx] = useState<number | null>(null);
  const [endDragIdx, setEndDragIdx] = useState<number | null>(null);
  const [isRunning, setIsRunning] = useState(false);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [duration, setDuration] = useState('8s');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [model, setModel] = useState('veo-3.1-fast');

  // Load tasks from DB
  useEffect(() => {
    (async () => {
      try {
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'start_end_frame').map((t: any) => ({
            id: t.id ?? t.ID, projectId: t.project_id ?? t.ProjectID ?? 0,
            type: t.type ?? t.Type, prompt: t.prompt ?? t.Prompt ?? '',
            status: (t.status ?? t.Status ?? 'pending') as any,
            model: t.model ?? t.Model ?? '', configJson: t.config_json ?? t.ConfigJSON ?? '{}',
            retryCount: 0, createdAt: t.created_at ?? '', updatedAt: t.updated_at ?? '',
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

  const makeHandleFiles = (setter: React.Dispatch<React.SetStateAction<UploadedImage[]>>) =>
    (files: File[]) => {
      const newImages = files.filter((f) => f.type.startsWith('image/'))
        .map((f) => ({ id: crypto.randomUUID(), file: f, url: URL.createObjectURL(f) }));
      setter((prev) => [...prev, ...newImages]);
    };

  const makeRemove = (setter: React.Dispatch<React.SetStateAction<UploadedImage[]>>) =>
    (id: string) => setter((prev) => { const img = prev.find((i) => i.id === id); if (img) URL.revokeObjectURL(img.url); return prev.filter((i) => i.id !== id); });

  const makeDragHandlers = (setter: React.Dispatch<React.SetStateAction<UploadedImage[]>>, dragIdx: number | null, setDragIdx: React.Dispatch<React.SetStateAction<number | null>>) => ({
    onDragStart: (i: number) => setDragIdx(i),
    onDragOver: (e: React.DragEvent, idx: number) => { e.preventDefault(); if (dragIdx === null || dragIdx === idx) return; setter((prev) => { const copy = [...prev]; const [item] = copy.splice(dragIdx, 1); copy.splice(idx, 0, item); return copy; }); setDragIdx(idx); },
    onDragEnd: () => setDragIdx(null),
  });

  const startDrag = makeDragHandlers(setStartImages, startDragIdx, setStartDragIdx);
  const endDrag = makeDragHandlers(setEndImages, endDragIdx, setEndDragIdx);
  const promptLines = useMemo(() => prompts.split('\n').filter((l) => l.trim()), [prompts]);

  const handleStart = async () => {
    if (promptLines.length === 0) { toast.error('Chưa có prompt'); return; }
    if (startImages.length === 0) { toast.error('Chưa upload ảnh Start'); return; }
    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${promptLines.length} video Start & End Frame...`);

    try {
      const project = await callBinding(
        () => CreateProject('Start End Frame', 'start_end_frame', JSON.stringify({ model, aspectRatio, duration })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      const taskInputs = promptLines.map((prompt) => ({
        type: 'start_end_frame', prompt, model,
        configJson: JSON.stringify({ aspectRatio, duration, model, subTab: 'frames' }),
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
          // Dùng GenerateVideo với subTab=frames
          const result = await callBinding(
            () => GenerateVideo(task.prompt, task.id, aspectRatio, 'x1', model, duration, ''),
            null as any
          );
          const filePaths: string[] = (result as any)?.filePaths || (result as any)?.paths || [];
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
        <div style={sectionHeader}>BƯỚC 1 — ẢNH START</div>
        <UploadZone onFiles={makeHandleFiles(setStartImages)} accept="image/*" multiple />
        <ImageThumbGrid images={startImages} onRemove={makeRemove(setStartImages)} dragIdx={startDragIdx} {...startDrag} />

        <div style={{ ...sectionHeader, marginTop: 20 }}>BƯỚC 2 — ẢNH END</div>
        <UploadZone onFiles={makeHandleFiles(setEndImages)} accept="image/*" multiple />
        <ImageThumbGrid images={endImages} onRemove={makeRemove(setEndImages)} dragIdx={endDragIdx} {...endDrag} />

        <div style={{ ...sectionHeader, marginTop: 20 }}>BƯỚC 3 — NHẬP PROMPT</div>
        <Textarea value={prompts} onChange={(e) => setPrompts(e.target.value)} placeholder="Nhập prompt, mỗi dòng tương ứng với 1 cặp start/end..." style={{ minHeight: 120 }} />
        <Button variant="outline" size="sm" icon={ClipboardPaste} style={{ marginTop: 8 }} onClick={async () => { try { const text = await navigator.clipboard.readText(); setPrompts((prev) => (prev ? prev + '\n' + text : text)); } catch {} }}>Dán hàng loạt</Button>
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={() => selectedIds.size === tasks.length ? setSelectedIds(new Set()) : setSelectedIds(new Set(tasks.map((t) => t.id)))}
        onRetry={() => {}} onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).catch(() => {}); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}} onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length} hasSelection={selectedIds.size > 0} hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflowY: 'auto' }}>
        <TaskTable tasks={tasks} selectedIds={selectedIds}
          onToggleSelect={(id) => setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; })}
          onSelectAll={() => selectedIds.size === tasks.length ? setSelectedIds(new Set()) : setSelectedIds(new Set(tasks.map((t) => t.id)))}
          onPreview={setPreviewTaskId} onRetry={() => {}}
          onDelete={(id) => { DeleteTasks([id]).catch(() => {}); setTasks((p) => p.filter((t) => t.id !== id)); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel />
    </div>
  );

  const dropdowns = [
    { label: 'Khung hình', value: aspectRatio, options: [{ value: '16:9', label: '16:9 (Ngang)' }, { value: '9:16', label: '9:16 (Dọc)' }], onChange: setAspectRatio },
    { label: 'Thời lượng', value: duration, options: [{ value: '5s', label: '5 giây' }, { value: '6s', label: '6 giây' }, { value: '8s', label: '8 giây' }], onChange: setDuration },
    { label: 'Model', value: model, options: [{ value: 'veo-3.1-fast', label: 'Veo 3.1 - Fast' }, { value: 'veo-3.1-quality', label: 'Veo 3.1 - Quality' }], onChange: setModel },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <PageHeader icon={Layers} title="Ảnh thành Video — Start & End Frame" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={42} />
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

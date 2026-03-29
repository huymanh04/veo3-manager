import React, { useState, useCallback, useRef, useEffect } from 'react';
import { ImageIcon, Plus, ClipboardPaste } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import { PageHeader } from '../components/shared/PageHeader';
import { ActionBar } from '../components/shared/ActionBar';
import { TaskTable } from '../components/shared/TaskTable';
import { PreviewGallery } from '../components/shared/PreviewGallery';
import { LogPanel } from '../components/shared/LogPanel';
import { BottomConfigBar } from '../components/shared/BottomConfigBar';
import { Button } from '../components/ui/Button';
import { Textarea } from '../components/ui/Textarea';
import { toast } from 'sonner';
import { callBinding } from '../lib/wails';
import { useLogStore } from '../stores/useLogStore';
import { CreateProject, CreateTasks, GenerateImage, OpenOutputFolder, GetTasks, DeleteTasks } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

export default function ImagePrompt() {
  const [textValue, setTextValue] = useState('');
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
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'image_prompt').map((t: any) => ({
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

  const promptLines = textValue.split('\n').filter((l) => l.trim());

  const handleStart = async () => {
    if (promptLines.length === 0) {
      toast.error('Chưa nhập prompt');
      return;
    }
    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${promptLines.length} ảnh...`);

    try {
      const project = await callBinding(
        () => CreateProject('Image from Prompt', 'image_prompt', JSON.stringify({ ratio, imageCount })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      const taskInputs = promptLines.map((prompt) => ({
        type: 'image_prompt', prompt, model: 'nano-banana-2',
        configJson: JSON.stringify({ aspectRatio: ratio, imageCount }),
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
          const result = await callBinding(
            () => GenerateImage(task.prompt, task.id, ratio, imageCount, model, ''),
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

  const toggleSelect = useCallback((id: number) => {
    setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; });
  }, []);
  const selectAll = useCallback(() => {
    setSelectedIds(selectedIds.size === tasks.length ? new Set() : new Set(tasks.map((t) => t.id)));
  }, [selectedIds.size, tasks]);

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
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', padding: 12, gap: 10, overflow: 'auto' }}>
      <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--text-muted)', fontWeight: 600, letterSpacing: 0.5 }}>
        NHẬP PROMPT (mỗi dòng = 1 ảnh)
      </div>
      <Textarea
        value={textValue}
        onChange={(e) => setTextValue(e.target.value)}
        placeholder="Nhập prompt để tạo ảnh, mỗi dòng 1 ảnh..."
        style={{ minHeight: 200, flex: 1 }}
      />
      <div style={{ display: 'flex', gap: 8 }}>
        <Button variant="outline" size="sm" icon={ClipboardPaste} onClick={async () => {
          try { const text = await navigator.clipboard.readText(); setTextValue((prev) => prev ? prev + '\n' + text : text); } catch {}
        }}>Dán hàng loạt</Button>
        <span style={{ fontSize: 12, color: 'var(--text-muted)', alignSelf: 'center' }}>
          {promptLines.length} prompt
        </span>
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={selectAll} onRetry={() => {}}
        onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).then(() => toast.success('Đã xóa')).catch(() => {}); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}} onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length} hasSelection={selectedIds.size > 0} hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflow: 'auto' }}>
        <TaskTable tasks={tasks} selectedIds={selectedIds} onToggleSelect={toggleSelect} onSelectAll={selectAll}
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
      <PageHeader icon={ImageIcon} title="AI Ảnh — Từ Prompt" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={35} />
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

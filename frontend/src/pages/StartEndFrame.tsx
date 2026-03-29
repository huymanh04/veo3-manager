import React, { useState, useCallback, useMemo, useEffect } from 'react';
import { Layers, X, ClipboardPaste } from 'lucide-react';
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
import { CreateProject, CreateTasks, GenerateImageToVideo, OpenOutputFolder, GetTasks, DeleteTasks, SelectMultipleFiles } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface FramePair {
  id: string;
  startPath: string;
  startName: string;
  endPath: string;
  endName: string;
  prompt: string;
}

export default function StartEndFrame() {
  const [pairs, setPairs] = useState<FramePair[]>([]);
  const [bulkPrompt, setBulkPrompt] = useState('');
  const [isRunning, setIsRunning] = useState(false);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [duration, setDuration] = useState('8s');
  const [resolution, setResolution] = useState('720p');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [model, setModel] = useState('veo-3.1-fast');

  useEffect(() => {
    (async () => {
      try {
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'start_end_frame').map((t: any) => ({
            id: t.id ?? t.ID, projectId: t.project_id ?? 0,
            type: t.type ?? t.Type, prompt: t.prompt ?? '',
            status: (t.status ?? 'pending') as any, model: t.model ?? '', configJson: t.config_json ?? '{}',
            retryCount: 0, createdAt: t.created_at ?? '', updatedAt: t.updated_at ?? '',
            outputs: ((t.outputs ?? t.Outputs) || []).map((o: any) => ({
              id: o.id ?? 0,
              filePath: '/localfile/' + (o.file_path ?? '').replace(/\\/g, '/'),
              fileType: o.file_type ?? 'video',
              thumbnailPath: '/localfile/' + (o.file_path ?? '').replace(/\\/g, '/'),
            })),
          }));
          setTasks(loaded);
        }
      } catch { /* ignore */ }
    })();
  }, []);

  const handleSelectStart = useCallback(async (pairId: string) => {
    try {
      const paths = await callBinding(() => SelectMultipleFiles('Chọn ảnh Start'), [] as string[]);
      if (paths && paths.length > 0) {
        setPairs((prev) => prev.map((p) => p.id === pairId ? { ...p, startPath: paths[0], startName: paths[0].split(/[\\/]/).pop() || '' } : p));
      }
    } catch { /* ignore */ }
  }, []);

  const handleSelectEnd = useCallback(async (pairId: string) => {
    try {
      const paths = await callBinding(() => SelectMultipleFiles('Chọn ảnh End'), [] as string[]);
      if (paths && paths.length > 0) {
        setPairs((prev) => prev.map((p) => p.id === pairId ? { ...p, endPath: paths[0], endName: paths[0].split(/[\\/]/).pop() || '' } : p));
      }
    } catch { /* ignore */ }
  }, []);

  const addPair = useCallback(() => {
    setPairs((prev) => [...prev, { id: crypto.randomUUID(), startPath: '', startName: '', endPath: '', endName: '', prompt: '' }]);
  }, []);

  const removePair = useCallback((id: string) => {
    setPairs((prev) => prev.filter((p) => p.id !== id));
  }, []);

  const updatePrompt = useCallback((id: string, prompt: string) => {
    setPairs((prev) => prev.map((p) => p.id === id ? { ...p, prompt } : p));
  }, []);

  const applyBulkPrompt = useCallback(() => {
    if (!bulkPrompt.trim()) return;
    setPairs((prev) => prev.map((p) => ({ ...p, prompt: p.prompt || bulkPrompt.trim() })));
    toast.success('Đã áp dụng prompt chung');
  }, [bulkPrompt]);

  const handleStart = async () => {
    const validPairs = pairs.filter((p) => p.startPath && p.prompt.trim());
    if (validPairs.length === 0) {
      toast.error('Cần ít nhất 1 cặp ảnh Start + prompt');
      return;
    }
    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${validPairs.length} video...`);

    try {
      const project = await callBinding(
        () => CreateProject('Start End Frame', 'start_end_frame', JSON.stringify({ model, aspectRatio, duration })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      const taskInputs = validPairs.map((p) => ({
        type: 'start_end_frame', prompt: p.prompt, model,
        configJson: JSON.stringify({ aspectRatio, duration, model, startPath: p.startPath, endPath: p.endPath }),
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
          const imgPath = validPairs[i]?.startPath || '';
          const endPath = validPairs[i]?.endPath || '';
          const result = await callBinding(
            () => GenerateImageToVideo(imgPath, task.prompt, task.id, duration, aspectRatio, model, resolution, endPath),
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
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
          <span style={{ fontSize: 11, fontWeight: 600, textTransform: 'uppercase', letterSpacing: 0.5, color: 'var(--text-muted)' }}>
            CẶP ẢNH START & END + PROMPT
          </span>
          <Button variant="primary" size="sm" onClick={addPair}>+ Thêm cặp</Button>
        </div>

        {pairs.length === 0 && (
          <div style={{ textAlign: 'center', padding: 40, color: 'var(--text-muted)', fontSize: 13 }}>
            Bấm "+ Thêm cặp" để bắt đầu
          </div>
        )}

        {pairs.map((pair, i) => (
          <div key={pair.id} style={{ marginBottom: 12, padding: 10, background: 'var(--bg-panel)', border: '1px solid var(--border)', borderRadius: 8 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 8 }}>
              <span style={{ fontSize: 12, fontWeight: 600, color: 'var(--text-primary)' }}>#{i + 1}</span>
              <div style={{ flex: 1 }} />
              <button onClick={() => removePair(pair.id)} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted)', cursor: 'pointer', padding: 2 }}>
                <X size={14} />
              </button>
            </div>

            {/* Start & End images */}
            <div style={{ display: 'flex', gap: 8, marginBottom: 8 }}>
              {/* Start */}
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 4 }}>Start Frame</div>
                {pair.startPath ? (
                  <div style={{ position: 'relative', aspectRatio: '16/9', borderRadius: 6, overflow: 'hidden', border: '1px solid var(--border)', background: 'var(--bg-card)' }}>
                    <img src={'/localfile/' + pair.startPath.replace(/\\/g, '/')} alt="Start" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                    <span style={{ position: 'absolute', bottom: 3, left: 3, background: 'rgba(0,0,0,0.7)', color: '#fff', fontSize: 9, padding: '1px 4px', borderRadius: 3 }}>{pair.startName}</span>
                  </div>
                ) : (
                  <Button variant="outline" size="sm" onClick={() => handleSelectStart(pair.id)} style={{ width: '100%', height: 60, justifyContent: 'center' }}>
                    Chọn ảnh Start
                  </Button>
                )}
              </div>
              {/* End */}
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 4 }}>End Frame (tùy chọn)</div>
                {pair.endPath ? (
                  <div style={{ position: 'relative', aspectRatio: '16/9', borderRadius: 6, overflow: 'hidden', border: '1px solid var(--border)', background: 'var(--bg-card)' }}>
                    <img src={'/localfile/' + pair.endPath.replace(/\\/g, '/')} alt="End" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                    <span style={{ position: 'absolute', bottom: 3, left: 3, background: 'rgba(0,0,0,0.7)', color: '#fff', fontSize: 9, padding: '1px 4px', borderRadius: 3 }}>{pair.endName}</span>
                  </div>
                ) : (
                  <Button variant="outline" size="sm" onClick={() => handleSelectEnd(pair.id)} style={{ width: '100%', height: 60, justifyContent: 'center' }}>
                    Chọn ảnh End
                  </Button>
                )}
              </div>
            </div>

            {/* Prompt */}
            <textarea
              value={pair.prompt}
              onChange={(e) => updatePrompt(pair.id, e.target.value)}
              placeholder="Prompt cho cặp ảnh này..."
              style={{ width: '100%', minHeight: 50, resize: 'vertical', padding: '6px 8px', fontSize: 12, background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', fontFamily: 'inherit', outline: 'none' }}
            />
          </div>
        ))}

        {/* Bulk prompt */}
        {pairs.length > 0 && (
          <div style={{ marginTop: 12, padding: 10, background: 'var(--bg-card)', borderRadius: 6, border: '1px solid var(--border-subtle)' }}>
            <div style={{ fontSize: 11, color: 'var(--text-muted)', marginBottom: 6 }}>Áp dụng prompt chung</div>
            <div style={{ display: 'flex', gap: 8 }}>
              <input value={bulkPrompt} onChange={(e) => setBulkPrompt(e.target.value)} placeholder="Prompt chung..." style={{ flex: 1, padding: '6px 8px', fontSize: 12, background: 'var(--bg-app)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', outline: 'none' }} />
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
        onRetry={() => {}} onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).then(() => toast.success('Đã xóa')).catch(() => {}); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}} onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length} hasSelection={selectedIds.size > 0} hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflowY: 'auto' }}>
        <TaskTable tasks={tasks} selectedIds={selectedIds}
          onToggleSelect={(id) => setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; })}
          onSelectAll={() => selectedIds.size === tasks.length ? setSelectedIds(new Set()) : setSelectedIds(new Set(tasks.map((t) => t.id)))}
          onPreview={setPreviewTaskId} onRetry={() => {}}
          onDelete={(id) => { DeleteTasks([id]).then(() => toast.success('Đã xóa')).catch(() => {}); setTasks((p) => p.filter((t) => t.id !== id)); }}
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
    { label: 'Model', value: model, options: [{ value: 'veo-3.1-fast', label: 'Veo 3.1 - Fast' }, { value: 'veo-3.1-fast-lp', label: 'Veo 3.1 - Fast [Lower Priority]' }, { value: 'veo-3.1-quality', label: 'Veo 3.1 - Quality' }], onChange: setModel },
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

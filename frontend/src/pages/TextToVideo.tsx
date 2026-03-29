import React, { useState, useCallback, useEffect, useRef } from 'react';
import { Video, ClipboardPaste } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import PageHeader from '../components/shared/PageHeader';
import ActionBar from '../components/shared/ActionBar';
import TaskTable from '../components/shared/TaskTable';
import PreviewGallery from '../components/shared/PreviewGallery';
import LogPanel from '../components/shared/LogPanel';
import BottomConfigBar from '../components/shared/BottomConfigBar';
import Button from '../components/ui/Button';
import Textarea from '../components/ui/Textarea';
import { toast } from 'sonner';
import { callBinding } from '../lib/wails';
import { useLogStore } from '../stores/useLogStore';
import { CreateProject, CreateTasks, GenerateVideo, OpenOutputFolder, GetLogs, GetTasks, DeleteTasks } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

const sectionHeader: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  letterSpacing: 0.5,
  marginBottom: 8,
};

export default function TextToVideo() {
  const [textValue, setTextValue] = useState('');
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [videoCount, setVideoCount] = useState('x1');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [model, setModel] = useState('veo-3.1-fast');
  const [duration, setDuration] = useState('8s');
  const [resolution, setResolution] = useState('720p');
  const [isRunning, setIsRunning] = useState(false);

  const promptLines = textValue.split('\n').filter((l) => l.trim());
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  // Load tasks từ DB khi mở tab (persist qua chuyển tab/restart)
  useEffect(() => {
    (async () => {
      try {
        // Lấy tất cả tasks gần đây (project_id=0 = tất cả, limit 100)
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'text_to_video').map((t: any) => ({
            id: t.id ?? t.ID,
            projectId: t.project_id ?? t.ProjectID ?? 0,
            type: t.type ?? t.Type ?? 'text_to_video',
            prompt: t.prompt ?? t.Prompt ?? '',
            status: (t.status ?? t.Status ?? 'pending') as any,
            model: t.model ?? t.Model ?? '',
            configJson: t.config_json ?? t.ConfigJSON ?? '{}',
            retryCount: t.retry_count ?? t.RetryCount ?? 0,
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

  // Poll logs từ DB mỗi 2s khi đang chạy
  useEffect(() => {
    if (isRunning) {
      const { addLog, logs } = useLogStore.getState();
      let lastLogCount = logs.length;

      pollRef.current = setInterval(async () => {
        try {
          const dbLogs = await callBinding(() => GetLogs(50), [] as any[]);
          if (!dbLogs || dbLogs.length === 0) return;

          const currentLogs = useLogStore.getState().logs;
          const existingIds = new Set(currentLogs.map(l => l.id));

          for (const log of dbLogs) {
            const id = (log as any).id || (log as any).ID;
            if (!existingIds.has(id)) {
              addLog({
                id,
                taskId: (log as any).task_id ?? (log as any).TaskID ?? null,
                level: ((log as any).level || (log as any).Level || 'info') as any,
                message: (log as any).message || (log as any).Message || '',
                createdAt: (log as any).created_at || (log as any).CreatedAt || new Date().toISOString(),
              });
            }
          }
        } catch { /* ignore */ }
      }, 2000);
    } else {
      if (pollRef.current) {
        clearInterval(pollRef.current);
        pollRef.current = null;
      }
    }
    return () => {
      if (pollRef.current) clearInterval(pollRef.current);
    };
  }, [isRunning]);

  const pasteFromClipboard = useCallback(async () => {
    try {
      const text = await navigator.clipboard.readText();
      setTextValue((prev) => (prev ? prev + '\n' + text : text));
    } catch { /* clipboard denied */ }
  }, []);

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

  // ═══════════ BẮT ĐẦU CHẠY ═══════════
  const handleStart = async () => {
    if (promptLines.length === 0) {
      toast.error('Chưa có prompt nào — hãy nhập prompt trước');
      return;
    }

    setIsRunning(true);
    toast.info(`Bắt đầu tạo ${promptLines.length} video...`);
    useLogStore.getState().addLog({
      id: Date.now(),
      taskId: null,
      level: 'info',
      message: `Bắt đầu tạo ${promptLines.length} video...`,
      createdAt: new Date().toISOString(),
    });

    try {
      // 1. Tạo project
      const project = await callBinding(
        () => CreateProject('Text to Video', 'text_to_video', JSON.stringify({ model, aspectRatio, videoCount })),
        null as any
      );
      if (!project) {
        toast.error('Không tạo được project');
        setIsRunning(false);
        return;
      }

      // 2. Tạo tasks trong DB
      const taskInputs = promptLines.map((prompt) => ({
        type: 'text_to_video',
        prompt,
        model,
        configJson: JSON.stringify({ aspectRatio, videoCount, model }),
      }));

      const dbTasks = await callBinding(
        () => CreateTasks(project.id, taskInputs),
        [] as any[]
      );

      // Convert sang frontend Task format
      const newTasks: Task[] = (dbTasks || []).map((t: any) => ({
        id: t.id,
        projectId: t.project_id,
        type: t.type,
        prompt: t.prompt,
        status: 'pending' as const,
        model: t.model,
        configJson: t.config_json,
        retryCount: 0,
        createdAt: t.created_at,
        updatedAt: t.updated_at,
        outputs: [],
      }));
      setTasks((prev) => [...newTasks, ...prev]);

      // 3. Chạy từng task
      for (let i = 0; i < newTasks.length; i++) {
        const task = newTasks[i];

        // Update status sang running
        setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'running' as const } : t));
        toast.info(`Đang tạo video ${i + 1}/${newTasks.length}: "${task.prompt.substring(0, 40)}..."`);
        useLogStore.getState().addLog({
          id: Date.now() + i,
          taskId: task.id,
          level: 'info',
          message: `Đang tạo video ${i + 1}/${newTasks.length}: "${task.prompt.substring(0, 40)}..."`,
          createdAt: new Date().toISOString(),
        });

        try {
          const result = await callBinding(
            () => GenerateVideo(task.prompt, task.id, aspectRatio, videoCount, model, duration, resolution, ''),
            null as any
          );

          // Update status + outputs
          const filePaths: string[] = (result as any)?.filePaths || (result as any)?.paths || [];
          const taskOutputs = filePaths.map((fp: string, idx: number) => ({
            id: Date.now() + idx,
            filePath: '/localfile/' + fp.replace(/\\/g, '/'),
            fileType: 'video' as const,
            thumbnailPath: '/localfile/' + fp.replace(/\\/g, '/'),
          }));
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'success' as const, outputs: taskOutputs } : t));
          toast.success(`Video ${i + 1} hoàn thành!`);
          useLogStore.getState().addLog({
            id: Date.now(),
            taskId: task.id,
            level: 'ok',
            message: `Video hoàn thành: "${task.prompt.substring(0, 40)}"`,
            createdAt: new Date().toISOString(),
          });
        } catch (e) {
          setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'error' as const } : t));
          toast.error(`Video ${i + 1} lỗi: ${e instanceof Error ? e.message : String(e)}`);
          useLogStore.getState().addLog({
            id: Date.now(),
            taskId: task.id,
            level: 'error',
            message: `Lỗi tạo video: ${e instanceof Error ? e.message : String(e)}`,
            createdAt: new Date().toISOString(),
          });
        }
      }

      toast.success(`Xong! ${newTasks.length} video đã xử lý`);
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
      useLogStore.getState().addLog({
        id: Date.now(),
        taskId: null,
        level: 'error',
        message: `Lỗi chung: ${e instanceof Error ? e.message : String(e)}`,
        createdAt: new Date().toISOString(),
      });
    } finally {
      setIsRunning(false);
    }
  };

  const handleStop = () => {
    setIsRunning(false);
    toast.info('Đã dừng');
  };

  const previewOutputs: TaskOutput[] = tasks.find((t) => t.id === previewTaskId)?.outputs ?? [];

  const dropdowns = [
    { label: 'Khung hình', value: aspectRatio, options: [
      { value: '16:9', label: '16:9 (Ngang)' },
      { value: '9:16', label: '9:16 (Dọc)' },
    ], onChange: setAspectRatio },
    { label: 'Thời lượng', value: duration, options: [
      { value: '4s', label: '4 giây' },
      { value: '6s', label: '6 giây' },
      { value: '8s', label: '8 giây' },
    ], onChange: setDuration },
    { label: 'Phân giải', value: resolution, options: [
      { value: '720p', label: '720p' },
      { value: '1080p', label: '1080p' },
      { value: '4k', label: '4K' },
    ], onChange: setResolution },
    { label: 'Số lượng', value: videoCount, options: [
      { value: 'x1', label: 'x1' },
      { value: 'x2', label: 'x2' },
      { value: 'x3', label: 'x3' },
      { value: 'x4', label: 'x4' },
    ], onChange: setVideoCount },
    { label: 'Model', value: model, options: [
      { value: 'veo-3.1-fast', label: 'Veo 3.1 - Fast' },
      { value: 'veo-3.1-fast-lp', label: 'Veo 3.1 - Fast [Lower Priority]' },
      { value: 'veo-3.1-quality', label: 'Veo 3.1 - Quality' },
    ], onChange: setModel },
  ];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', padding: 12, gap: 10, overflow: 'auto' }}>
      <div style={sectionHeader}>DANH SÁCH PROMPT VIDEO</div>
      <Textarea
        value={textValue}
        onChange={(e) => setTextValue(e.target.value)}
        placeholder="Nhập prompt video, mỗi dòng một prompt..."
        style={{ flex: 1, minHeight: 200 }}
      />
      <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>
        {promptLines.length} prompt
      </div>
      <div style={{ display: 'flex', gap: 8 }}>
        <Button variant="outline" size="sm" icon={ClipboardPaste} onClick={pasteFromClipboard}>
          Thêm từ clipboard
        </Button>
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={selectAll}
        onRetry={() => {}}
        onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).then(() => { toast.success('Đã xóa'); }).catch((e) => { toast.error('Lỗi xóa: ' + e); }); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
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
          onDelete={(id) => { DeleteTasks([id]).then(() => { toast.success('Đã xóa'); }).catch((e) => { toast.error('Lỗi xóa: ' + e); }); setTasks((p) => p.filter((t) => t.id !== id)); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel taskIds={tasks.map(t => t.id)} />
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={Video} title="Chữ thành Video" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={35} minLeftPx={280} minRightPx={400} />
      </div>
      <BottomConfigBar
        dropdowns={dropdowns}
        onStart={handleStart}
        onStop={handleStop}
        onOpenResults={() => { callBinding(() => OpenOutputFolder(), undefined as void); }}
        isRunning={isRunning}
        progress={isRunning ? { total: tasks.length, completed: tasks.filter((t) => t.status === 'success').length } : null}
      />
    </div>
  );
}

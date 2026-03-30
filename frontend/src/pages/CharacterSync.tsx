import React, { useState, useCallback, useEffect } from 'react';
import { Users, X } from 'lucide-react';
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
import { CreateProject, CreateTasks, GenerateCharacterVideo, OpenOutputFolder, GetTasks, DeleteTasks, SelectMultipleFiles } from '../../wailsjs/go/main/App';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface Character {
  id: string;
  path: string;
  name: string; // tên file gốc
  varName: string; // biến trong prompt: a, b, c...
  charName: string; // tên nhân vật (hiển thị trên Google Flow)
}

const defaultVars = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];

export default function CharacterSync() {
  const [characters, setCharacters] = useState<Character[]>([]);
  const [prompt, setPrompt] = useState('');
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);
  const [isRunning, setIsRunning] = useState(false);

  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [videoCount, setVideoCount] = useState('x1');
  const [model, setModel] = useState('veo-3.1-fast');

  useEffect(() => {
    (async () => {
      try {
        const dbTasks = await callBinding(() => GetTasks(0, '', '', 100, 0), [] as any[]);
        if (dbTasks && dbTasks.length > 0) {
          const loaded: Task[] = dbTasks.filter((t: any) => (t.type ?? t.Type) === 'character_sync').map((t: any) => ({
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

  const handleSelectImages = useCallback(async () => {
    try {
      const paths = await callBinding(() => SelectMultipleFiles('Chọn ảnh nhân vật'), [] as string[]);
      if (paths && paths.length > 0) {
        const newChars = paths.map((p: string, i: number) => ({
          id: crypto.randomUUID(),
          path: p,
          name: p.split(/[\\/]/).pop() || '',
          varName: defaultVars[characters.length + i] || `v${characters.length + i + 1}`,
          charName: (p.split(/[\\/]/).pop() || '').replace(/\.[^.]+$/, ''),
        }));
        setCharacters((prev) => [...prev, ...newChars]);
      }
    } catch { /* ignore */ }
  }, [characters.length]);

  const removeCharacter = useCallback((id: string) => {
    setCharacters((prev) => prev.filter((c) => c.id !== id));
  }, []);

  const updateCharName = useCallback((id: string, charName: string) => {
    setCharacters((prev) => prev.map((c) => c.id === id ? { ...c, charName } : c));
  }, []);

  const updateVarName = useCallback((id: string, varName: string) => {
    setCharacters((prev) => prev.map((c) => c.id === id ? { ...c, varName } : c));
  }, []);

  const handleStart = async () => {
    if (characters.length === 0) {
      toast.error('Chưa chọn ảnh nhân vật');
      return;
    }
    if (!prompt.trim()) {
      toast.error('Chưa nhập prompt');
      return;
    }
    setIsRunning(true);
    toast.info('Bắt đầu tạo video đồng bộ nhân vật...');

    try {
      const project = await callBinding(
        () => CreateProject('Character Sync', 'character_sync', JSON.stringify({ model, aspectRatio, videoCount })),
        null as any
      );
      if (!project) { toast.error('Không tạo được project'); setIsRunning(false); return; }

      // Prompt template raw: giữ {a}, {b} — backend sẽ parse
      const promptTemplate = prompt.trim();
      // Mapping: varName → charName (tên asset trên Google Flow)
      const varMap = Object.fromEntries(characters.map(c => [c.varName, c.charName]));

      const taskInputs = [{
        type: 'character_sync',
        prompt: promptTemplate,
        model,
        configJson: JSON.stringify({ aspectRatio, videoCount, model, varMap, characters: characters.map(c => ({ path: c.path, varName: c.varName, charName: c.charName })) }),
      }];

      const dbTasks = await callBinding(() => CreateTasks(project.id, taskInputs), [] as any[]);
      const newTasks: Task[] = (dbTasks || []).map((t: any) => ({
        id: t.id, projectId: t.project_id, type: t.type, prompt: t.prompt,
        status: 'pending' as const, model: t.model, configJson: t.config_json,
        retryCount: 0, createdAt: t.created_at, updatedAt: t.updated_at, outputs: [],
      }));
      setTasks((prev) => [...newTasks, ...prev]);

      const task = newTasks[0];
      setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'running' as const } : t));

      try {
        const imagePaths = characters.map(c => c.path);
        const charNames = characters.map(c => c.charName);
        const result = await callBinding(
          () => GenerateCharacterVideo(promptTemplate, task.id, aspectRatio, videoCount, model, imagePaths, charNames),
          null as any
        );
        const filePaths: string[] = (result as any)?.paths || (result as any)?.filePaths || [];
        const taskOutputs = filePaths.map((fp: string, idx: number) => ({
          id: Date.now() + idx,
          filePath: '/localfile/' + fp.replace(/\\/g, '/'),
          fileType: 'video' as const,
          thumbnailPath: '/localfile/' + fp.replace(/\\/g, '/'),
        }));
        setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'success' as const, outputs: taskOutputs } : t));
        toast.success('Video hoàn thành!');
      } catch (e) {
        setTasks((prev) => prev.map((t) => t.id === task.id ? { ...t, status: 'error' as const } : t));
        toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
      }
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
    } finally {
      setIsRunning(false);
    }
  };

  const previewOutputs: TaskOutput[] = tasks.find((t) => t.id === previewTaskId)?.outputs ?? [];

  const dropdowns = [
    { label: 'Khung hình', value: aspectRatio, options: [{ value: '16:9', label: '16:9 (Ngang)' }, { value: '9:16', label: '9:16 (Dọc)' }], onChange: setAspectRatio },
    { label: 'Số lượng', value: videoCount, options: [{ value: 'x1', label: 'x1' }, { value: 'x2', label: 'x2' }, { value: 'x3', label: 'x3' }, { value: 'x4', label: 'x4' }], onChange: setVideoCount },
    { label: 'Model', value: model, options: [{ value: 'veo-3.1-fast', label: 'Veo 3.1 - Fast' }, { value: 'veo-3.1-fast-lp', label: 'Veo 3.1 - Fast [Lower Priority]' }, { value: 'veo-3.1-quality', label: 'Veo 3.1 - Quality' }], onChange: setModel },
  ];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
        <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--text-muted)', fontWeight: 600, letterSpacing: 0.5, marginBottom: 10 }}>
          NHÂN VẬT
        </div>
        <Button variant="primary" size="sm" onClick={handleSelectImages} style={{ marginBottom: 12, width: '100%', justifyContent: 'center' }}>
          Chọn ảnh nhân vật
        </Button>

        {characters.map((ch) => (
          <div key={ch.id} style={{ display: 'flex', gap: 10, padding: 8, marginBottom: 8, background: 'var(--bg-panel)', border: '1px solid var(--border)', borderRadius: 8, alignItems: 'center' }}>
            {/* Biến */}
            <div style={{ width: 32, textAlign: 'center', flexShrink: 0 }}>
              <input
                value={ch.varName}
                onChange={(e) => updateVarName(ch.id, e.target.value)}
                style={{ width: 28, padding: '2px 4px', fontSize: 13, fontWeight: 700, textAlign: 'center', background: 'var(--accent-dim)', border: '1px solid var(--accent)', borderRadius: 4, color: 'var(--accent)', outline: 'none' }}
              />
            </div>
            {/* Thumbnail */}
            <div style={{ width: 50, height: 50, flexShrink: 0, borderRadius: 6, overflow: 'hidden', background: 'var(--bg-card)' }}>
              <img src={'/localfile/' + ch.path.replace(/\\/g, '/')} alt={ch.name} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
            </div>
            {/* Tên nhân vật (dùng làm tên asset trên Google Flow) */}
            <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 2 }}>
              <input
                value={ch.charName}
                onChange={(e) => updateCharName(ch.id, e.target.value)}
                placeholder="Tên nhân vật (dùng trong @mention)..."
                style={{ padding: '4px 8px', fontSize: 13, background: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 4, color: 'var(--text-primary)', outline: 'none', fontWeight: 500 }}
              />
              <span style={{ fontSize: 10, color: 'var(--text-muted)' }}>Dùng {`{${ch.varName}}`} trong prompt → @{ch.charName}</span>
            </div>
            <button onClick={() => removeCharacter(ch.id)} style={{ background: 'transparent', border: 'none', color: 'var(--text-muted)', cursor: 'pointer', padding: 2 }}>
              <X size={14} />
            </button>
          </div>
        ))}

        <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--text-muted)', fontWeight: 600, letterSpacing: 0.5, marginTop: 16, marginBottom: 8 }}>
          PROMPT
        </div>
        <Textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder={characters.length > 0
            ? `Dùng {${characters.map(c => c.varName).join('}, {')}} để tham chiếu nhân vật.\nVD: {${characters[0]?.varName || 'a'}} đang đi bộ trên phố...`
            : "Thêm nhân vật trước, rồi viết prompt dùng {a}, {b}..."
          }
          style={{ minHeight: 120 }}
        />
        {characters.length > 0 && (
          <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 6, lineHeight: 1.6 }}>
            <div>{characters.length} nhân vật: {characters.map(c => `{${c.varName}} = @${c.charName}`).join(', ')}</div>
            <div style={{ marginTop: 4 }}>Automation: upload ảnh → đặt tên → gõ @ chọn nhân vật trong prompt</div>
          </div>
        )}
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={() => setSelectedIds(selectedIds.size === tasks.length ? new Set() : new Set(tasks.map((t) => t.id)))}
        onRetry={() => {}} onDelete={() => { const ids = Array.from(selectedIds); DeleteTasks(ids).catch(() => {}); setTasks((p) => p.filter((t) => !selectedIds.has(t.id))); setSelectedIds(new Set()); }}
        onDownloadAll={() => {}} onDownloadSelected={() => {}}
        allSelected={tasks.length > 0 && selectedIds.size === tasks.length} hasSelection={selectedIds.size > 0} hasCompleted={tasks.some((t) => t.status === 'success')}
      />
      <div style={{ flex: 1, overflowY: 'auto' }}>
        <TaskTable tasks={tasks} selectedIds={selectedIds}
          onToggleSelect={(id) => setSelectedIds((prev) => { const n = new Set(prev); n.has(id) ? n.delete(id) : n.add(id); return n; })}
          onSelectAll={() => setSelectedIds(selectedIds.size === tasks.length ? new Set() : new Set(tasks.map((t) => t.id)))}
          onPreview={setPreviewTaskId} onRetry={() => {}}
          onDelete={(id) => { DeleteTasks([id]).catch(() => {}); setTasks((p) => p.filter((t) => t.id !== id)); }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel taskIds={tasks.map(t => t.id)} />
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={Users} title="Đồng bộ Nhân vật" />
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <ResizableSplit left={inputPanel} right={outputPanel} defaultLeftPercent={38} />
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

import React, { useState, useCallback, useMemo } from 'react';
import { Users, X, Sparkles } from 'lucide-react';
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

interface Character {
  id: string;
  file: File;
  url: string;
  varName: string;
}

const sectionHeader: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  letterSpacing: 0.5,
  marginBottom: 8,
};

const defaultVarNames = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];

export default function CharacterSync() {
  const [characters, setCharacters] = useState<Character[]>([]);
  const [template, setTemplate] = useState('');

  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  const [videoCount, setVideoCount] = useState('1');
  const [duration, setDuration] = useState('8s');
  const [aspectRatio, setAspectRatio] = useState('16:9');
  const [model, setModel] = useState('veo-3');
  const [quality, setQuality] = useState('standard');
  const [isRunning, setIsRunning] = useState(false);

  const handleFiles = useCallback((files: File[]) => {
    setCharacters((prev) => {
      const startIdx = prev.length;
      const newChars = files.map((file, i) => ({
        id: crypto.randomUUID(),
        file,
        url: URL.createObjectURL(file),
        varName: defaultVarNames[startIdx + i] || `var${startIdx + i + 1}`,
      }));
      return [...prev, ...newChars];
    });
  }, []);

  const removeCharacter = useCallback((id: string) => {
    setCharacters((prev) => {
      const ch = prev.find((c) => c.id === id);
      if (ch) URL.revokeObjectURL(ch.url);
      return prev.filter((c) => c.id !== id);
    });
  }, []);

  const updateVarName = useCallback((id: string, varName: string) => {
    setCharacters((prev) => prev.map((c) => (c.id === id ? { ...c, varName } : c)));
  }, []);

  // Render template preview with highlighted variables
  const renderedPreview = useMemo(() => {
    if (!template) return null;
    const varPattern = /\{([^}]+)\}/g;
    const parts: React.ReactNode[] = [];
    let lastIndex = 0;
    let match: RegExpExecArray | null;

    while ((match = varPattern.exec(template)) !== null) {
      if (match.index > lastIndex) {
        parts.push(<span key={lastIndex}>{template.slice(lastIndex, match.index)}</span>);
      }
      const varText = match[1];
      const isKnownVar = characters.some((c) => c.varName === varText);
      parts.push(
        <span
          key={match.index}
          style={{
            background: isKnownVar ? 'var(--accent-dim, rgba(59,130,246,0.15))' : 'var(--bg-card)',
            color: isKnownVar ? 'var(--accent)' : 'var(--text-muted)',
            padding: '0 4px',
            borderRadius: 2,
            fontWeight: 500,
          }}
        >
          {`{${varText}}`}
        </span>
      );
      lastIndex = match.index + match[0].length;
    }
    if (lastIndex < template.length) {
      parts.push(<span key={lastIndex}>{template.slice(lastIndex)}</span>);
    }
    return parts;
  }, [template, characters]);

  const generateTasks = useCallback(() => {
    if (!template || characters.length === 0) return;
    // For now, create a single task replacing all variables with character names
    let resolved = template;
    characters.forEach((ch) => {
      resolved = resolved.replaceAll(`{${ch.varName}}`, ch.file.name.replace(/\.[^.]+$/, ''));
    });
    const newTask: Task = {
      id: Date.now(),
      projectId: 1,
      type: 'character-sync',
      prompt: resolved,
      status: 'pending',
      model: model,
      configJson: JSON.stringify({ videoCount, duration, aspectRatio, quality }),
      retryCount: 0,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      outputs: [],
    };
    setTasks((prev) => [...prev, newTask]);
  }, [template, characters, model, videoCount, duration, aspectRatio, quality]);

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
    { label: 'Số video', value: videoCount, options: ['1', '2', '3', '4'].map((v) => ({ value: v, label: v })), onChange: setVideoCount },
    { label: 'Duration', value: duration, options: ['5s', '8s', '10s', '15s'].map((v) => ({ value: v, label: v })), onChange: setDuration },
    { label: 'Aspect Ratio', value: aspectRatio, options: ['16:9', '9:16', '1:1'].map((v) => ({ value: v, label: v })), onChange: setAspectRatio },
    { label: 'Model', value: model, options: [{ value: 'veo-3', label: 'Veo 3' }, { value: 'veo-2', label: 'Veo 2' }], onChange: setModel },
    { label: 'Quality', value: quality, options: [{ value: 'standard', label: 'Standard' }, { value: 'high', label: 'High' }], onChange: setQuality },
  ];

  const inputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', padding: 12, gap: 10, overflow: 'auto' }}>
      <div style={sectionHeader}>NHÂN VẬT</div>
      <UploadZone onFiles={handleFiles} accept="image/*" multiple>
        <span>Kéo thả ảnh nhân vật vào đây</span>
      </UploadZone>

      {characters.map((ch) => (
        <div
          key={ch.id}
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 10,
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 8,
            padding: '10px 12px',
            marginBottom: 6,
          }}
        >
          <img
            src={ch.url}
            alt=""
            style={{ width: 52, height: 52, borderRadius: 6, objectFit: 'cover', flexShrink: 0 }}
          />
          <input
            value={ch.varName}
            onChange={(e) => updateVarName(ch.id, e.target.value)}
            style={{
              flex: 1,
              background: 'var(--bg-panel)',
              border: '1px solid var(--border)',
              borderRadius: 4,
              padding: '4px 8px',
              fontSize: 13,
              color: 'var(--text-primary)',
              outline: 'none',
            }}
            placeholder="Tên biến"
          />
          <button
            onClick={() => removeCharacter(ch.id)}
            style={{
              width: 28,
              height: 28,
              borderRadius: 4,
              background: 'transparent',
              border: '1px solid var(--border)',
              color: 'var(--text-muted)',
              cursor: 'pointer',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              padding: 0,
              flexShrink: 0,
            }}
          >
            <X size={14} />
          </button>
        </div>
      ))}

      <div style={{ ...sectionHeader, marginTop: 8 }}>PROMPT TEMPLATE</div>
      <Textarea
        value={template}
        onChange={(e) => setTemplate(e.target.value)}
        placeholder="Nhập prompt sử dụng {tên_biến}..."
        style={{ minHeight: 120 }}
      />

      {template && (
        <div
          style={{
            fontSize: 13,
            lineHeight: 1.7,
            color: 'var(--text-secondary)',
            background: 'var(--bg-card)',
            border: '1px solid var(--border)',
            borderRadius: 6,
            padding: '8px 12px',
            whiteSpace: 'pre-wrap',
            wordBreak: 'break-word',
          }}
        >
          {renderedPreview}
        </div>
      )}

      <Button variant="primary" size="sm" icon={Sparkles} onClick={generateTasks}>
        Tạo Tasks
      </Button>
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
      <PageHeader icon={Users} title="Đồng bộ Nhân vật" />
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

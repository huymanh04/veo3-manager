import React, { useState, useCallback, useRef } from 'react';
import { ImageIcon, Plus, ClipboardPaste } from 'lucide-react';
import ResizableSplit from '../components/layout/ResizableSplit';
import { PageHeader } from '../components/shared/PageHeader';
import { ActionBar } from '../components/shared/ActionBar';
import { TaskTable } from '../components/shared/TaskTable';
import { PreviewGallery } from '../components/shared/PreviewGallery';
import { LogPanel } from '../components/shared/LogPanel';
import { BottomConfigBar } from '../components/shared/BottomConfigBar';
import { PromptList } from '../components/shared/PromptList';
import { Button } from '../components/ui/Button';
import { Textarea } from '../components/ui/Textarea';
import type { Task, TaskOutput } from '../stores/useTaskStore';

interface PromptItem {
  id: string;
  text: string;
  selected: boolean;
}

const sectionHeader: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  letterSpacing: 0.5,
  marginBottom: 8,
};

export default function ImagePrompt() {
  // Prompt list state
  const [items, setItems] = useState<PromptItem[]>([]);
  const [textValue, setTextValue] = useState('');
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  // Task state
  const [tasks, setTasks] = useState<Task[]>([]);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [previewTaskId, setPreviewTaskId] = useState<number | null>(null);

  // Config state
  const [ratio, setRatio] = useState('1:1');
  const [model, setModel] = useState('imagen-3');
  const [variants, setVariants] = useState('1');
  const [resolution, setResolution] = useState('1024x1024');
  const [isRunning, setIsRunning] = useState(false);

  const addSingle = useCallback(() => {
    const text = textValue.trim();
    if (!text) return;
    setItems((prev) => [...prev, { id: crypto.randomUUID(), text, selected: true }]);
    setTextValue('');
  }, [textValue]);

  const addBulk = useCallback(() => {
    const lines = textValue.split('\n').filter((l) => l.trim());
    if (!lines.length) return;
    const newItems = lines.map((line) => ({ id: crypto.randomUUID(), text: line.trim(), selected: true }));
    setItems((prev) => [...prev, ...newItems]);
    setTextValue('');
  }, [textValue]);

  const toggleSelect = useCallback((id: number) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      next.has(id) ? next.delete(id) : next.add(id);
      return next;
    });
  }, []);

  const selectAll = useCallback(() => {
    if (selectedIds.size === tasks.length) {
      setSelectedIds(new Set());
    } else {
      setSelectedIds(new Set(tasks.map((t) => t.id)));
    }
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
      <div style={sectionHeader}>DANH SÁCH PROMPT</div>
      <div style={{ flex: 1, minHeight: 0, overflow: 'auto' }}>
        <PromptList
          items={items}
          onToggle={(id) => setItems((prev) => prev.map((i) => (i.id === id ? { ...i, selected: !i.selected } : i)))}
          onReorder={(from, to) => {
            setItems((prev) => {
              const next = [...prev];
              const [item] = next.splice(from, 1);
              next.splice(to, 0, item);
              return next;
            });
          }}
          onRemove={(id) => setItems((prev) => prev.filter((i) => i.id !== id))}
          onEdit={(id, text) => setItems((prev) => prev.map((i) => (i.id === id ? { ...i, text } : i)))}
        />
      </div>
      <Textarea
        ref={textareaRef}
        value={textValue}
        onChange={(e) => setTextValue(e.target.value)}
        placeholder="Nhập prompt mới..."
        style={{ minHeight: 100 }}
      />
      <div style={{ display: 'flex', gap: 8 }}>
        <Button variant="primary" size="sm" icon={Plus} onClick={addSingle}>
          Thêm
        </Button>
        <Button variant="outline" size="sm" icon={ClipboardPaste} onClick={addBulk}>
          Dán hàng loạt
        </Button>
      </div>
    </div>
  );

  const outputPanel = (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <ActionBar
        onSelectAll={selectAll}
        onRetry={() => {}}
        onDelete={() => {
          setTasks((prev) => prev.filter((t) => !selectedIds.has(t.id)));
          setSelectedIds(new Set());
        }}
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
          onDelete={(id) => {
            setTasks((prev) => prev.filter((t) => t.id !== id));
            setSelectedIds((prev) => { const n = new Set(prev); n.delete(id); return n; });
          }}
        />
      </div>
      <PreviewGallery outputs={previewOutputs} onDownload={() => {}} />
      <LogPanel />
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={ImageIcon} title="AI Ảnh — Từ Prompt" />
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

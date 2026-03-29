import React, { useState, useEffect, useMemo, useRef } from 'react';
import { Library as LibraryIcon, Film, Image as ImageIcon, Search, Eye, RefreshCw, Trash2, Inbox, X, Download, ChevronLeft, ChevronRight } from 'lucide-react';
import { PageHeader } from '../components/shared/PageHeader';
import { CustomDropdown } from '../components/shared/CustomDropdown';
import { StatusBadge } from '../components/shared/StatusBadge';
import { Input } from '../components/ui/Input';
import { callBinding } from '../lib/wails';
import { GetTasks, DeleteTasks, RetryTasks } from '../../wailsjs/go/main/App';
import type { database } from '../../wailsjs/go/models';
import { toast } from 'sonner';

const statusFilterOptions = [
  { value: 'all', label: 'Tất cả' },
  { value: 'pending', label: 'Chờ' },
  { value: 'running', label: 'Đang tạo' },
  { value: 'success', label: 'Hoàn thành' },
  { value: 'error', label: 'Lỗi' },
];

function localFileUrl(filePath: string): string {
  if (!filePath) return '';
  if (filePath.startsWith('/localfile/')) return filePath;
  return '/localfile/' + filePath.replace(/\\/g, '/');
}

export default function Library() {
  const [tasks, setTasks] = useState<database.Task[]>([]);
  const [statusFilter, setStatusFilter] = useState('all');
  const [searchText, setSearchText] = useState('');
  const [hoveredId, setHoveredId] = useState<number | null>(null);
  const [viewingTask, setViewingTask] = useState<database.Task | null>(null);
  const [viewingIdx, setViewingIdx] = useState(0);

  const loadTasks = async () => {
    const status = statusFilter === 'all' ? '' : statusFilter;
    const result = await callBinding(() => GetTasks(0, status, searchText, 200, 0), []);
    setTasks(result ?? []);
  };

  useEffect(() => {
    loadTasks();
    const interval = setInterval(loadTasks, 5000);
    return () => clearInterval(interval);
  }, [statusFilter, searchText]);

  const filtered = tasks;

  const handleDelete = async (id: number) => {
    try {
      await callBinding(() => DeleteTasks([id]), undefined as void);
      toast.success('Đã xóa task');
      loadTasks();
    } catch { toast.error('Lỗi khi xóa'); }
  };

  const handleRetry = async (id: number) => {
    try {
      await callBinding(() => RetryTasks([id]), undefined as void);
      toast.success('Đã thêm lại vào hàng đợi');
      loadTasks();
    } catch { toast.error('Lỗi khi retry'); }
  };

  const getFirstOutput = (task: database.Task) => {
    if (!task.outputs || task.outputs.length === 0) return null;
    return task.outputs[0];
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <PageHeader icon={LibraryIcon} title="Thư Viện" />

      {/* Filter bar */}
      <div style={{ display: 'flex', alignItems: 'center', padding: '12px 16px', gap: 8, borderBottom: '1px solid var(--border)', flexShrink: 0 }}>
        <CustomDropdown label="Trạng thái" value={statusFilter} options={statusFilterOptions} onChange={setStatusFilter} />
        <div style={{ position: 'relative', flex: 1, maxWidth: 280 }}>
          <Search size={14} style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)', pointerEvents: 'none' }} />
          <Input value={searchText} onChange={(e) => setSearchText(e.target.value)} placeholder="Tìm kiếm..." style={{ paddingLeft: 32 }} />
        </div>
        <span style={{ fontSize: 12, color: 'var(--text-muted)', marginLeft: 'auto' }}>{filtered.length} kết quả</span>
      </div>

      {/* Grid */}
      <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
        {filtered.length === 0 ? (
          <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', height: '100%', gap: 12, color: 'var(--text-muted)' }}>
            <Inbox size={40} />
            <span style={{ fontSize: 14 }}>Chưa có nội dung nào</span>
          </div>
        ) : (
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12 }}>
            {filtered.map((task) => {
              const output = getFirstOutput(task);
              const isVideo = output?.file_type === 'video';
              return (
                <div
                  key={task.id}
                  onMouseEnter={() => setHoveredId(task.id)}
                  onMouseLeave={() => setHoveredId(null)}
                  style={{ background: 'var(--bg-panel)', border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden', position: 'relative' }}
                >
                  {/* Thumbnail */}
                  <div style={{ aspectRatio: '16/9', background: 'var(--bg-card)', width: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', overflow: 'hidden' }}>
                    {output ? (
                      isVideo ? (
                        <video
                          src={localFileUrl(output.file_path)}
                          style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                          muted
                          onMouseEnter={(e) => (e.target as HTMLVideoElement).play().catch(() => {})}
                          onMouseLeave={(e) => { const v = e.target as HTMLVideoElement; v.pause(); v.currentTime = 0; }}
                        />
                      ) : (
                        <img src={localFileUrl(output.file_path)} alt="" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                      )
                    ) : (
                      task.status === 'success' ? <Film size={28} style={{ color: 'var(--text-muted)' }} /> :
                      task.status === 'running' ? <div className="animate-spin" style={{ width: 24, height: 24, border: '2px solid var(--border)', borderTopColor: 'var(--accent)', borderRadius: '50%' }} /> :
                      <Film size={28} style={{ color: 'var(--text-muted)' }} />
                    )}
                  </div>

                  {/* Content */}
                  <div style={{ padding: '10px 12px' }}>
                    <div style={{ fontSize: 12, color: 'var(--text-primary)', display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden', lineHeight: 1.4, minHeight: 34 }}>
                      {task.prompt}
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginTop: 8 }}>
                      <StatusBadge status={task.status as 'pending' | 'running' | 'success' | 'error'} />
                      <span style={{ fontSize: 12, color: 'var(--text-muted)', background: 'var(--bg-card)', padding: '2px 6px', borderRadius: 4 }}>
                        {task.model || task.type}
                      </span>
                      {task.outputs && task.outputs.length > 0 && (
                        <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                          {task.outputs.length} file
                        </span>
                      )}
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 6 }}>{task.created_at}</div>
                  </div>

                  {/* Hover overlay */}
                  {hoveredId === task.id && (
                    <div style={{ position: 'absolute', inset: 0, background: 'rgba(0,0,0,0.6)', display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 8 }}>
                      {output && (
                        <OverlayBtn icon={Eye} label="Xem" onClick={() => { setViewingTask(task); setViewingIdx(0); }} />
                      )}
                      <OverlayBtn icon={RefreshCw} label="Tạo lại" onClick={() => handleRetry(task.id)} />
                      <OverlayBtn icon={Trash2} label="Xóa" onClick={() => handleDelete(task.id)} />
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Media viewer modal */}
      {viewingTask && (
        <MediaViewer
          task={viewingTask}
          currentIdx={viewingIdx}
          onChangeIdx={setViewingIdx}
          onClose={() => setViewingTask(null)}
        />
      )}
    </div>
  );
}

function OverlayBtn({ icon: Icon, label, onClick }: { icon: React.ElementType; label: string; onClick: () => void }) {
  return (
    <button
      onClick={(e) => { e.stopPropagation(); onClick(); }}
      style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, background: 'rgba(255,255,255,0.1)', border: '1px solid rgba(255,255,255,0.2)', borderRadius: 6, padding: '8px 12px', color: '#fff', cursor: 'pointer', fontSize: 11 }}
    >
      <Icon size={16} />
      {label}
    </button>
  );
}

function MediaViewer({ task, currentIdx, onChangeIdx, onClose }: {
  task: database.Task;
  currentIdx: number;
  onChangeIdx: (i: number) => void;
  onClose: () => void;
}) {
  const outputs = task.outputs ?? [];
  const current = outputs[currentIdx];
  if (!current) return null;

  const isVideo = current.file_type === 'video';
  const url = localFileUrl(current.file_path);

  return (
    <div
      onClick={onClose}
      style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.85)', zIndex: 1000, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center' }}
    >
      <div onClick={(e) => e.stopPropagation()} style={{ position: 'relative', maxWidth: '90vw', maxHeight: '85vh' }}>
        {/* Close */}
        <button onClick={onClose} style={{ position: 'absolute', top: -40, right: 0, background: 'none', border: 'none', color: '#fff', cursor: 'pointer' }}>
          <X size={24} />
        </button>

        {/* Media */}
        {isVideo ? (
          <video src={url} controls autoPlay style={{ maxWidth: '90vw', maxHeight: '80vh', borderRadius: 8 }} />
        ) : (
          <img src={url} alt="" style={{ maxWidth: '90vw', maxHeight: '80vh', borderRadius: 8, objectFit: 'contain' }} />
        )}

        {/* Nav arrows */}
        {outputs.length > 1 && (
          <>
            {currentIdx > 0 && (
              <button onClick={() => onChangeIdx(currentIdx - 1)} style={{ position: 'absolute', left: -48, top: '50%', transform: 'translateY(-50%)', background: 'rgba(255,255,255,0.15)', border: 'none', borderRadius: '50%', width: 36, height: 36, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#fff', cursor: 'pointer' }}>
                <ChevronLeft size={20} />
              </button>
            )}
            {currentIdx < outputs.length - 1 && (
              <button onClick={() => onChangeIdx(currentIdx + 1)} style={{ position: 'absolute', right: -48, top: '50%', transform: 'translateY(-50%)', background: 'rgba(255,255,255,0.15)', border: 'none', borderRadius: '50%', width: 36, height: 36, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#fff', cursor: 'pointer' }}>
                <ChevronRight size={20} />
              </button>
            )}
          </>
        )}
      </div>

      {/* Info bar */}
      <div style={{ marginTop: 16, textAlign: 'center', color: 'var(--text-secondary)', fontSize: 13, maxWidth: 600 }}>
        <div style={{ marginBottom: 4 }}>{task.prompt}</div>
        <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
          {currentIdx + 1} / {outputs.length} &middot; {task.model || task.type} &middot; {task.created_at}
        </div>
      </div>
    </div>
  );
}

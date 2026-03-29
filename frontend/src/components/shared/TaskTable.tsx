import React from 'react';
import { Film, RefreshCw, Trash2 } from 'lucide-react';
import type { Task } from '../../stores/useTaskStore';
import { Checkbox } from '../ui/Checkbox';
import { StatusBadge } from './StatusBadge';

function localFileUrl(path: string): string {
  if (!path) return '';
  if (path.startsWith('/localfile/')) return path;
  return '/localfile/' + path.replace(/\\/g, '/');
}

interface TaskTableProps {
  tasks: Task[];
  selectedIds: Set<number>;
  onToggleSelect: (id: number) => void;
  onSelectAll: () => void;
  onPreview: (id: number) => void;
  onRetry: (id: number) => void;
  onDelete: (id: number) => void;
}

const headerStyle: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  padding: '8px 12px',
  whiteSpace: 'nowrap',
};

const cellStyle: React.CSSProperties = {
  padding: '8px 12px',
  fontSize: 13,
  verticalAlign: 'middle',
};

const IconBtn: React.FC<{ icon: React.ElementType; hoverColor: string; onClick: () => void }> = ({ icon: Icon, hoverColor, onClick }) => (
  <button
    onClick={onClick}
    style={{
      width: 24,
      height: 24,
      display: 'inline-flex',
      alignItems: 'center',
      justifyContent: 'center',
      background: 'transparent',
      border: 'none',
      borderRadius: 4,
      cursor: 'pointer',
      color: 'var(--text-muted)',
      transition: 'color 150ms',
    }}
    onMouseEnter={(e) => { e.currentTarget.style.color = hoverColor; }}
    onMouseLeave={(e) => { e.currentTarget.style.color = 'var(--text-muted)'; }}
  >
    <Icon size={14} />
  </button>
);

export const TaskTable: React.FC<TaskTableProps> = ({
  tasks,
  selectedIds,
  onToggleSelect,
  onSelectAll,
  onPreview,
  onRetry,
  onDelete,
}) => {
  const allSelected = tasks.length > 0 && tasks.every((t) => selectedIds.has(t.id));

  return (
    <div style={{ overflowX: 'auto', flex: 1 }}>
      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr style={{ background: 'var(--bg-panel)', borderBottom: '1px solid var(--border)' }}>
            <th style={{ ...headerStyle, width: 36 }}>
              <Checkbox checked={allSelected} onChange={onSelectAll} />
            </th>
            <th style={{ ...headerStyle, width: 36 }}>#</th>
            <th style={{ ...headerStyle, width: 68 }}>Xem</th>
            <th style={headerStyle}>Trạng thái</th>
            <th style={headerStyle}>Model</th>
            <th style={{ ...headerStyle, width: '40%' }}>Prompt</th>
            <th style={{ ...headerStyle, width: 72 }}>Thao tác</th>
          </tr>
        </thead>
        <tbody>
          {tasks.map((task, idx) => {
            const selected = selectedIds.has(task.id);
            return (
              <tr
                key={task.id}
                style={{
                  borderBottom: '1px solid var(--border-subtle)',
                  background: selected ? 'var(--bg-selected)' : 'transparent',
                  transition: 'background 100ms',
                  cursor: 'pointer',
                }}
                onMouseEnter={(e) => { if (!selected) e.currentTarget.style.background = 'var(--bg-hover)'; }}
                onMouseLeave={(e) => { if (!selected) e.currentTarget.style.background = 'transparent'; }}
              >
                <td style={cellStyle}>
                  <Checkbox checked={selected} onChange={() => onToggleSelect(task.id)} />
                </td>
                <td style={{ ...cellStyle, width: 30, fontFamily: 'monospace', fontSize: 11, color: 'var(--text-muted)' }}>
                  {idx + 1}
                </td>
                <td style={cellStyle}>
                  <div
                    onClick={() => onPreview(task.id)}
                    style={{
                      width: 56,
                      height: 36,
                      borderRadius: 4,
                      background: 'var(--bg-card)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      overflow: 'hidden',
                      cursor: 'pointer',
                    }}
                  >
                    {task.outputs.length > 0 ? (
                      task.outputs[0].fileType === 'image' || task.outputs[0].filePath.endsWith('.png') || task.outputs[0].filePath.endsWith('.jpg') ? (
                        <img
                          src={localFileUrl(task.outputs[0].filePath)}
                          alt=""
                          style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                        />
                      ) : (
                        <video
                          src={localFileUrl(task.outputs[0].filePath)}
                          muted
                          preload="metadata"
                          style={{ width: '100%', height: '100%', objectFit: 'cover' }}
                          onLoadedData={(e) => {
                            (e.target as HTMLVideoElement).currentTime = 1;
                          }}
                        />
                      )
                    ) : (
                      <Film size={16} style={{ color: 'var(--text-muted)' }} />
                    )}
                  </div>
                </td>
                <td style={cellStyle}>
                  <StatusBadge status={task.status as 'pending' | 'running' | 'success' | 'error'} />
                </td>
                <td style={{ ...cellStyle, fontSize: 12, color: 'var(--text-secondary)' }}>{task.model}</td>
                <td
                  style={{
                    ...cellStyle,
                    maxWidth: 300,
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {task.prompt}
                </td>
                <td style={cellStyle}>
                  <div style={{ display: 'flex', gap: 2 }}>
                    <IconBtn icon={RefreshCw} hoverColor="var(--accent)" onClick={() => onRetry(task.id)} />
                    <IconBtn icon={Trash2} hoverColor="var(--red)" onClick={() => onDelete(task.id)} />
                  </div>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
};

export default TaskTable;

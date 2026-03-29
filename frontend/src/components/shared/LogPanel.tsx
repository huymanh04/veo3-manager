import React, { useState, useRef, useEffect, useCallback } from 'react';
import { Terminal, Trash2, ChevronDown, ChevronUp } from 'lucide-react';
import { useLogStore } from '../../stores/useLogStore';
import { useLogListener } from '../../hooks/useEvents';
import type { LogLevel } from '../../stores/useLogStore';

const levelColor: Record<LogLevel, string> = {
  ok: 'var(--green)',
  error: 'var(--red)',
  warn: 'var(--orange)',
  captcha: 'var(--purple)',
  info: 'var(--text-secondary)',
};

const levelLabel: Record<LogLevel, string> = {
  ok: '✓',
  error: '✗',
  warn: '⚠',
  captcha: '🔒',
  info: 'ℹ',
};

export const LogPanel: React.FC<{ taskIds?: number[] }> = ({ taskIds }) => {
  const [expanded, setExpanded] = useState(true);
  const { logs: allLogs, clearLogs } = useLogStore();
  const logs = taskIds ? allLogs.filter((l) => l.taskId === null || taskIds.includes(l.taskId!)) : allLogs;
  const scrollRef = useRef<HTMLDivElement>(null);
  const [panelHeight, setPanelHeight] = useState(250);
  const dragging = useRef(false);
  const startY = useRef(0);
  const startH = useRef(0);

  // Listen to Wails log:update events
  useLogListener();

  // Auto-scroll to bottom
  useEffect(() => {
    if (expanded && scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [logs.length, expanded]);

  // Drag resize handlers
  const onMouseDown = useCallback((e: React.MouseEvent) => {
    e.preventDefault();
    dragging.current = true;
    startY.current = e.clientY;
    startH.current = panelHeight;

    const onMouseMove = (ev: MouseEvent) => {
      if (!dragging.current) return;
      const delta = startY.current - ev.clientY;
      setPanelHeight(Math.max(80, Math.min(600, startH.current + delta)));
    };
    const onMouseUp = () => {
      dragging.current = false;
      document.removeEventListener('mousemove', onMouseMove);
      document.removeEventListener('mouseup', onMouseUp);
    };
    document.addEventListener('mousemove', onMouseMove);
    document.addEventListener('mouseup', onMouseUp);
  }, [panelHeight]);

  return (
    <div style={{ display: 'flex', flexDirection: 'column' }}>
      {/* Drag handle / resizer */}
      {expanded && (
        <div
          onMouseDown={onMouseDown}
          style={{
            height: 4,
            cursor: 'row-resize',
            background: 'var(--border)',
            flexShrink: 0,
            transition: 'background 0.15s',
          }}
          onMouseEnter={(e) => { (e.target as HTMLElement).style.background = 'var(--accent)'; }}
          onMouseLeave={(e) => { if (!dragging.current) (e.target as HTMLElement).style.background = 'var(--border)'; }}
        />
      )}

      {/* Header */}
      <div
        onClick={() => setExpanded(!expanded)}
        style={{
          padding: '8px 12px',
          cursor: 'pointer',
          borderTop: expanded ? 'none' : '1px solid var(--border)',
          background: 'var(--bg-panel)',
          display: 'flex',
          alignItems: 'center',
          gap: 6,
          userSelect: 'none',
          flexShrink: 0,
        }}
      >
        <Terminal size={14} style={{ color: 'var(--orange)' }} />
        <span style={{ fontSize: 12, fontWeight: 600, color: 'var(--text-primary)', flex: 1 }}>
          Nhật ký vận hành
          {logs.length > 0 && <span style={{ color: 'var(--text-muted)', fontWeight: 400, marginLeft: 6 }}>({logs.length})</span>}
        </span>
        <button
          onClick={(e) => { e.stopPropagation(); clearLogs(); }}
          style={{
            background: 'transparent',
            border: 'none',
            cursor: 'pointer',
            color: 'var(--text-muted)',
            padding: 2,
            display: 'flex',
          }}
          title="Xóa tất cả log"
        >
          <Trash2 size={13} />
        </button>
        {expanded ? <ChevronUp size={14} style={{ color: 'var(--text-muted)' }} /> : <ChevronDown size={14} style={{ color: 'var(--text-muted)' }} />}
      </div>

      {/* Content */}
      {expanded && (
        <div
          ref={scrollRef}
          style={{
            background: '#080c12',
            fontFamily: "'JetBrains Mono', monospace",
            fontSize: 11,
            lineHeight: 1.8,
            padding: '8px 12px',
            height: panelHeight,
            overflowY: 'auto',
            flexShrink: 0,
          }}
        >
          {logs.length === 0 && (
            <div style={{ color: 'var(--text-muted)', fontStyle: 'italic' }}>Chưa có log nào.</div>
          )}
          {logs.map((log) => (
            <div key={log.id} style={{ color: levelColor[log.level] }}>
              <span style={{ color: 'var(--text-muted)', marginRight: 8 }}>
                {new Date(log.createdAt).toLocaleTimeString('vi-VN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
              </span>
              <span style={{ marginRight: 6 }}>{levelLabel[log.level]}</span>
              {log.message}
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

export default LogPanel;

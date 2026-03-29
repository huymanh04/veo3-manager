import React, { useEffect, useState, useRef, useCallback } from 'react';
import { LayoutDashboard, BarChart3, CheckCircle, XCircle, Loader2, Inbox } from 'lucide-react';
import { PageHeader } from '../components/shared/PageHeader';
import { StatusBadge } from '../components/shared/StatusBadge';
import { LogPanel } from '../components/shared/LogPanel';
import { callBinding } from '../lib/wails';
import { GetDashboardStats, GetRecentTasks } from '../../wailsjs/go/main/App';
import { useWailsEvent } from '../hooks/useEvents';
import type { database } from '../../wailsjs/go/models';

const statCards = [
  { label: 'Tổng tasks', icon: BarChart3, color: 'var(--accent)', key: 'total' as const },
  { label: 'Hoàn thành', icon: CheckCircle, color: 'var(--green)', key: 'completed' as const },
  { label: 'Lỗi', icon: XCircle, color: 'var(--red)', key: 'failed' as const },
  { label: 'Đang chạy', icon: Loader2, color: 'var(--orange)', key: 'running' as const },
];

const thStyle: React.CSSProperties = {
  fontSize: 11,
  textTransform: 'uppercase',
  color: 'var(--text-muted)',
  fontWeight: 600,
  padding: '8px 12px',
  textAlign: 'left',
  whiteSpace: 'nowrap',
};

const tdStyle: React.CSSProperties = {
  padding: '8px 12px',
  fontSize: 13,
  color: 'var(--text-primary)',
  borderTop: '1px solid var(--border-subtle)',
};

export default function Dashboard() {
  const [counts, setCounts] = useState({ total: 0, completed: 0, failed: 0, running: 0 });
  const [recentTasks, setRecentTasks] = useState<database.Task[]>([]);

  const fetchData = async () => {
    callBinding(
      () => GetDashboardStats(),
      { total: 0, completed: 0, failed: 0, running: 0 } as database.DashboardStats,
    ).then((stats) => {
      if (stats) {
        setCounts({
          total: stats.total ?? 0,
          completed: stats.completed ?? 0,
          failed: stats.failed ?? 0,
          running: stats.running ?? 0,
        });
      }
    }).catch(() => {});

    callBinding(() => GetRecentTasks(10), []).then((tasks) => {
      setRecentTasks(tasks ?? []);
    }).catch(() => {});
  };

  // Listen to task:update events for instant refresh
  const onTaskUpdate = useCallback(() => {
    fetchData();
  }, []);
  useWailsEvent('task:update', onTaskUpdate);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 5000);
    return () => clearInterval(interval);
  }, []);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <PageHeader icon={LayoutDashboard} title="Dashboard" />

      <div style={{ flex: 1, overflowY: 'auto', display: 'flex', flexDirection: 'column' }}>
        {/* Stats grid */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, padding: 16 }}>
          {statCards.map((card) => {
            const Icon = card.icon;
            return (
              <div
                key={card.key}
                style={{
                  background: 'var(--bg-panel)',
                  border: '1px solid var(--border)',
                  borderRadius: 8,
                  padding: '16px 20px',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 14,
                }}
              >
                <Icon size={24} style={{ color: card.color, flexShrink: 0 }} />
                <div>
                  <div style={{ fontSize: 28, fontWeight: 700, color: 'var(--text-primary)', lineHeight: 1 }}>
                    {counts[card.key]}
                  </div>
                  <div style={{ fontSize: 12, color: 'var(--text-secondary)', marginTop: 4 }}>
                    {card.label}
                  </div>
                </div>
              </div>
            );
          })}
        </div>

        {/* Recent tasks */}
        <div style={{ padding: '0 16px 16px', flex: 1 }}>
          <div style={{ fontSize: 11, textTransform: 'uppercase', color: 'var(--text-muted)', fontWeight: 600, letterSpacing: 0.5, marginBottom: 10 }}>
            TASKS GẦN ĐÂY
          </div>

          <div style={{ background: 'var(--bg-panel)', border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
            {recentTasks.length === 0 ? (
              <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', padding: 40, gap: 10, color: 'var(--text-muted)' }}>
                <Inbox size={32} />
                <span style={{ fontSize: 13 }}>Chưa có task nào</span>
              </div>
            ) : (
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr style={{ background: 'var(--bg-card)' }}>
                    <th style={thStyle}>#</th>
                    <th style={thStyle}>Type</th>
                    <th style={{ ...thStyle, width: '50%' }}>Prompt</th>
                    <th style={thStyle}>Status</th>
                    <th style={thStyle}>Time</th>
                  </tr>
                </thead>
                <tbody>
                  {recentTasks.map((task, i) => (
                    <tr key={task.id} style={{ background: i % 2 === 0 ? 'transparent' : 'var(--bg-card)' }}>
                      <td style={tdStyle}>{task.id}</td>
                      <td style={tdStyle}>
                        <span style={{ fontSize: 12, color: 'var(--text-muted)', background: 'var(--bg-card)', padding: '2px 6px', borderRadius: 4 }}>
                          {task.type}
                        </span>
                      </td>
                      <td style={{ ...tdStyle, maxWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {task.prompt}
                      </td>
                      <td style={tdStyle}>
                        <StatusBadge status={task.status as 'pending' | 'running' | 'success' | 'error'} />
                      </td>
                      <td style={{ ...tdStyle, fontSize: 12, color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>
                        {task.created_at}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        </div>
      </div>

      {/* Log Panel */}
      <LogPanel />
    </div>
  );
}

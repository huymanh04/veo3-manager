import React from 'react';
import { Loader2 } from 'lucide-react';

type Status = 'pending' | 'running' | 'success' | 'error';

interface StatusBadgeProps {
  status: Status;
}

const config: Record<Status, { bg: string; color: string; border: string; text: string }> = {
  pending: { bg: 'var(--bg-hover)', color: 'var(--text-secondary)', border: '1px solid var(--border)', text: 'Chờ' },
  running: { bg: 'var(--accent-dim)', color: 'var(--accent)', border: '1px solid rgba(47,129,247,0.3)', text: 'Đang tạo' },
  success: { bg: 'var(--green-dim)', color: 'var(--green)', border: '1px solid rgba(63,185,80,0.3)', text: 'Hoàn thành' },
  error: { bg: 'var(--red-dim)', color: 'var(--red)', border: '1px solid rgba(248,81,73,0.3)', text: 'Lỗi' },
};

export const StatusBadge: React.FC<StatusBadgeProps> = ({ status }) => {
  const c = config[status];

  return (
    <span
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: 4,
        padding: '3px 8px',
        borderRadius: 4,
        fontSize: 11,
        fontWeight: 500,
        background: c.bg,
        color: c.color,
        border: c.border,
        whiteSpace: 'nowrap',
      }}
    >
      {c.text}
      {status === 'running' && (
        <Loader2
          size={12}
          style={{ animation: 'spin 1s linear infinite' }}
        />
      )}
      <style>{`@keyframes spin { to { transform: rotate(360deg); } }`}</style>
    </span>
  );
};

export default StatusBadge;

import React, { useState, useMemo } from 'react';
import { Library as LibraryIcon, Film, Search, Eye, RefreshCw, Trash2, Inbox } from 'lucide-react';
import { PageHeader } from '../components/shared/PageHeader';
import { CustomDropdown } from '../components/shared/CustomDropdown';
import { StatusBadge } from '../components/shared/StatusBadge';
import { Input } from '../components/ui/Input';

type Status = 'pending' | 'running' | 'success' | 'error';

interface LibraryItem {
  id: number;
  prompt: string;
  status: Status;
  model: string;
  thumbnailUrl: string | null;
  createdAt: string;
}

const statusFilterOptions = [
  { value: 'all', label: 'Tất cả' },
  { value: 'pending', label: 'Chờ' },
  { value: 'running', label: 'Đang tạo' },
  { value: 'success', label: 'Hoàn thành' },
  { value: 'error', label: 'Lỗi' },
];

export default function Library() {
  const [items] = useState<LibraryItem[]>([]);
  const [statusFilter, setStatusFilter] = useState('all');
  const [searchText, setSearchText] = useState('');
  const [hoveredId, setHoveredId] = useState<number | null>(null);

  const filtered = useMemo(() => {
    return items.filter((item) => {
      if (statusFilter !== 'all' && item.status !== statusFilter) return false;
      if (searchText && !item.prompt.toLowerCase().includes(searchText.toLowerCase())) return false;
      return true;
    });
  }, [items, statusFilter, searchText]);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
      <PageHeader icon={LibraryIcon} title="Thư Viện" />

      {/* Filter bar */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          padding: '12px 16px',
          gap: 8,
          borderBottom: '1px solid var(--border)',
          flexShrink: 0,
        }}
      >
        <CustomDropdown
          label="Trạng thái"
          value={statusFilter}
          options={statusFilterOptions}
          onChange={setStatusFilter}
        />
        <div style={{ position: 'relative', flex: 1, maxWidth: 280 }}>
          <Search size={14} style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)', pointerEvents: 'none' }} />
          <Input
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
            placeholder="Tìm kiếm..."
            style={{ paddingLeft: 32 }}
          />
        </div>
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
            {filtered.map((item) => (
              <div
                key={item.id}
                onMouseEnter={() => setHoveredId(item.id)}
                onMouseLeave={() => setHoveredId(null)}
                style={{
                  background: 'var(--bg-panel)',
                  border: '1px solid var(--border)',
                  borderRadius: 8,
                  overflow: 'hidden',
                  position: 'relative',
                }}
              >
                {/* Thumbnail */}
                <div style={{ aspectRatio: '16/9', background: 'var(--bg-card)', width: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  {item.thumbnailUrl ? (
                    <img src={item.thumbnailUrl} alt="" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  ) : (
                    <Film size={28} style={{ color: 'var(--text-muted)' }} />
                  )}
                </div>

                {/* Content */}
                <div style={{ padding: '10px 12px' }}>
                  <div
                    style={{
                      fontSize: 12,
                      color: 'var(--text-primary)',
                      display: '-webkit-box',
                      WebkitLineClamp: 2,
                      WebkitBoxOrient: 'vertical',
                      overflow: 'hidden',
                      lineHeight: 1.4,
                      minHeight: 34,
                    }}
                  >
                    {item.prompt}
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginTop: 8 }}>
                    <StatusBadge status={item.status} />
                    <span
                      style={{
                        fontSize: 12,
                        color: 'var(--text-muted)',
                        background: 'var(--bg-card)',
                        padding: '2px 6px',
                        borderRadius: 4,
                      }}
                    >
                      {item.model}
                    </span>
                  </div>
                  <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 6 }}>
                    {item.createdAt}
                  </div>
                </div>

                {/* Hover overlay */}
                {hoveredId === item.id && (
                  <div
                    style={{
                      position: 'absolute',
                      inset: 0,
                      background: 'rgba(0,0,0,0.6)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      gap: 8,
                    }}
                  >
                    {[
                      { icon: Eye, label: 'Xem' },
                      { icon: RefreshCw, label: 'Tạo lại' },
                      { icon: Trash2, label: 'Xóa' },
                    ].map(({ icon: Icon, label }) => (
                      <button
                        key={label}
                        onClick={() => {}}
                        style={{
                          display: 'flex',
                          flexDirection: 'column',
                          alignItems: 'center',
                          gap: 4,
                          background: 'rgba(255,255,255,0.1)',
                          border: '1px solid rgba(255,255,255,0.2)',
                          borderRadius: 6,
                          padding: '8px 12px',
                          color: '#fff',
                          cursor: 'pointer',
                          fontSize: 11,
                        }}
                      >
                        <Icon size={16} />
                        {label}
                      </button>
                    ))}
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

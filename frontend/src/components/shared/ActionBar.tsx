import React from 'react';
import { RefreshCw, Trash2, Download, Sparkles } from 'lucide-react';
import { Button } from '../ui/Button';
import { Checkbox } from '../ui/Checkbox';

interface ActionBarProps {
  onSelectAll: () => void;
  onRetry: () => void;
  onDelete: () => void;
  onDownloadAll: () => void;
  onDownloadSelected: () => void;
  onGenerate?: () => void;
  allSelected: boolean;
  hasSelection: boolean;
  hasCompleted: boolean;
}

export const ActionBar: React.FC<ActionBarProps> = ({
  onSelectAll,
  onRetry,
  onDelete,
  onDownloadAll,
  onDownloadSelected,
  onGenerate,
  allSelected,
  hasSelection,
  hasCompleted,
}) => {
  return (
    <div
      style={{
        background: 'var(--bg-panel)',
        borderBottom: '1px solid var(--border)',
        padding: '8px 12px',
        display: 'flex',
        flexWrap: 'wrap',
        alignItems: 'center',
        gap: 6,
      }}
    >
      <div
        style={{ display: 'inline-flex', alignItems: 'center', gap: 5, cursor: 'pointer', fontSize: 12, color: 'var(--text-secondary)' }}
        onClick={onSelectAll}
      >
        <Checkbox checked={allSelected} onChange={() => {/* handled by parent div onClick */}} />
        Chọn tất cả
      </div>

      <Button variant="primary" size="sm" icon={RefreshCw} disabled={!hasSelection} onClick={onRetry}>
        Tạo lại
      </Button>
      <Button variant="danger" size="sm" icon={Trash2} disabled={!hasSelection} onClick={onDelete}>
        Xóa dòng
      </Button>
      <Button variant="success" size="sm" icon={Download} disabled={!hasCompleted} onClick={onDownloadAll}>
        Tải hết
      </Button>
      <Button
        variant="outline"
        size="sm"
        icon={Download}
        disabled={!hasSelection}
        onClick={onDownloadSelected}
        style={{ borderColor: 'var(--green)', color: 'var(--green)' }}
      >
        Tải chọn
      </Button>
      {onGenerate && (
        <Button variant="purple" size="sm" icon={Sparkles} onClick={onGenerate}>
          Sản sinh
        </Button>
      )}
    </div>
  );
};

export default ActionBar;

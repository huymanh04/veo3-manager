import React, { useState } from 'react';
import { ShieldAlert } from 'lucide-react';
import { Button } from '../ui/Button';
import { Textarea } from '../ui/Textarea';

interface CaptchaModalProps {
  open: boolean;
  onClose: () => void;
  onSolve: (token: string) => void;
  captchaType: string;
  siteKey: string;
  pageUrl: string;
}

export const CaptchaModal: React.FC<CaptchaModalProps> = ({ open, onClose, onSolve, captchaType, siteKey, pageUrl }) => {
  const [token, setToken] = useState('');

  if (!open) return null;

  return (
    <div
      style={{
        position: 'fixed',
        inset: 0,
        background: 'rgba(0,0,0,0.6)',
        zIndex: 100,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
      }}
      onClick={onClose}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          background: 'var(--bg-panel)',
          border: '1px solid var(--border)',
          borderRadius: 8,
          maxWidth: 480,
          width: '90%',
          padding: 20,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
          <ShieldAlert size={18} style={{ color: 'var(--red)' }} />
          <span style={{ fontSize: 15, fontWeight: 600, color: 'var(--text-primary)' }}>Giải CAPTCHA thủ công</span>
        </div>

        <div style={{ fontSize: 12, color: 'var(--text-secondary)', marginBottom: 12, display: 'flex', flexDirection: 'column', gap: 4 }}>
          <div><strong>Type:</strong> {captchaType}</div>
          <div><strong>Site Key:</strong> {siteKey.length > 30 ? siteKey.slice(0, 30) + '...' : siteKey}</div>
          <div><strong>URL:</strong> {pageUrl}</div>
        </div>

        <Textarea
          value={token}
          onChange={(e) => setToken(e.target.value)}
          placeholder="Dán token CAPTCHA vào đây..."
          style={{ minHeight: 100, marginBottom: 16 }}
        />

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <Button variant="ghost" size="md" onClick={onClose}>Hủy</Button>
          <Button variant="primary" size="md" disabled={!token.trim()} onClick={() => { onSolve(token.trim()); setToken(''); }}>
            Gửi Token
          </Button>
        </div>
      </div>
    </div>
  );
};

export default CaptchaModal;

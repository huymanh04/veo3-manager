import { useState, useEffect } from 'react';
import PageHeader from '../components/shared/PageHeader';
import CustomDropdown from '../components/shared/CustomDropdown';
import Button from '../components/ui/Button';
import Input from '../components/ui/Input';
import Toggle from '../components/ui/Toggle';
import { useSettingsStore } from '../stores/useSettingsStore';
import { toast } from 'sonner';
import { callBinding } from '../lib/wails';
import {
  GetSettings,
  SaveSettings,
  FindChrome,
  SelectFolder,
  CheckConnection,
  CheckCaptchaBalance,
  AutoLogin,
  OpenLabsPage,
  CaptureAPI,
  ConnectAndCapture,
  GetWSFrames,
  DeleteProfile,
} from '../../wailsjs/go/main/App';
import {
  Settings as SettingsIcon,
  Monitor,
  Gauge,
  ShieldCheck,
  Brain,
  FolderOpen,
  Eye,
  EyeOff,
  Save,
} from 'lucide-react';

export default function Settings() {
  const { settings, setSetting, setSettings } = useSettingsStore();
  const [form, setForm] = useState<Record<string, string>>({});
  const [showPassword, setShowPassword] = useState<Record<string, boolean>>({});
  const [wsData, setWsData] = useState<Record<string, any> | null>(null);

  useEffect(() => {
    // Load settings from Go backend on mount
    callBinding(() => GetSettings(), {}).then((result) => {
      if (Object.keys(result).length > 0) {
        setSettings(result);
        setForm({ ...settings, ...result });
      } else {
        setForm({ ...settings });
      }
    }).catch(() => {
      setForm({ ...settings });
    });
  }, []);

  useEffect(() => {
    // Auto-detect Chrome if empty
    if (!form.chrome_path) {
      callBinding(() => FindChrome(), '').then((path) => {
        if (path) {
          setForm((f) => ({ ...f, chrome_path: path }));
        }
      }).catch(() => {});
    }
  }, [form.chrome_path]);

  const update = (key: string, value: string) => {
    setForm((f) => ({ ...f, [key]: value }));
  };

  const handleSave = async () => {
    try {
      Object.entries(form).forEach(([k, v]) => setSetting(k, v));
      await callBinding(() => SaveSettings(form), undefined as void);
      toast.success('Lưu cấu hình thành công!');
    } catch (e) {
      toast.error('Lỗi khi lưu cấu hình: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleSelectFolder = async (key: string) => {
    try {
      const folder = await callBinding(() => SelectFolder(), '');
      if (folder) {
        update(key, folder);
      }
    } catch (e) {
      toast.error('Không thể chọn thư mục');
    }
  };

  // Helper: lưu form vào DB trước khi gọi action
  const saveFirst = async () => {
    await callBinding(() => SaveSettings(form), undefined as void);
    Object.entries(form).forEach(([k, v]) => setSetting(k, v));
  };

  const handleCheckConnection = async () => {
    try {
      await saveFirst();
      const result = await callBinding(() => CheckConnection(), '');
      if (result === 'connected') {
        toast.success('Kết nối thành công!');
      } else {
        toast.error('Không thể kết nối: ' + result);
      }
    } catch (e) {
      toast.error('Lỗi kiểm tra kết nối: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleCheckCaptchaBalance = async () => {
    try {
      await saveFirst();
      const balance = await callBinding(() => CheckCaptchaBalance(), -1);
      if (balance >= 0) {
        toast.success(`Số dư: $${balance.toFixed(4)}`);
      } else {
        toast.error('Không thể kiểm tra số dư');
      }
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleOpenLabs = async () => {
    try {
      await callBinding(() => OpenLabsPage(), undefined as void);
      toast.success('Đã mở Google Labs — hãy đăng nhập Google trong Chrome');
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleCaptureAPI = async () => {
    try {
      toast.info('Đang bắt cookies & tokens từ Google Labs...');
      const result = await callBinding(() => CaptureAPI(), {} as Record<string, unknown>);
      if (result && (result as any).cookies > 0) {
        toast.success(`Bắt API thành công! ${(result as any).cookies} cookies, ${(result as any).tokens} tokens`);
      } else {
        toast.warning('Không bắt được data — hãy đảm bảo đã login và đang ở labs.google.com');
      }
    } catch (e) {
      toast.error('Lỗi bắt API: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleConnectChrome = async () => {
    try {
      await saveFirst();
      toast.info('Đang kết nối Chrome & mở Google Flow...');
      const result = await callBinding(() => ConnectAndCapture(), {} as Record<string, unknown>);
      if (result) {
        setWsData(result as any);
        toast.success('Kết nối thành công!');
      }
    } catch (e) {
      toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const handleAutoLogin = async () => {
    try {
      await saveFirst();
      toast.info('Đang khởi động trình duyệt và đăng nhập...');
      await callBinding(() => AutoLogin(), undefined as void);
      toast.success('Tự động đăng nhập thành công!');
    } catch (e) {
      toast.error('Lỗi đăng nhập: ' + (e instanceof Error ? e.message : String(e)));
    }
  };

  const toggleShow = (key: string) =>
    setShowPassword((s) => ({ ...s, [key]: !s[key] }));

  const sectionStyle: React.CSSProperties = {
    background: 'var(--bg-panel)',
    border: '1px solid var(--border)',
    borderRadius: 8,
    padding: '16px 20px',
    marginBottom: 12,
  };

  const sectionHeaderStyle: React.CSSProperties = {
    display: 'flex',
    alignItems: 'center',
    gap: 8,
    fontWeight: 600,
    fontSize: 14,
    color: 'var(--text-primary)',
    borderBottom: '1px solid var(--border-subtle)',
    paddingBottom: 10,
    marginBottom: 14,
  };

  const fieldStyle: React.CSSProperties = { marginBottom: 12 };
  const labelStyle: React.CSSProperties = {
    fontSize: 12,
    color: 'var(--text-secondary)',
    marginBottom: 5,
    display: 'block',
  };
  const rowStyle: React.CSSProperties = {
    display: 'flex',
    gap: 8,
    flexWrap: 'wrap',
    marginBottom: 12,
  };
  const toggleRowStyle: React.CSSProperties = {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: '8px 0',
    borderBottom: '1px solid var(--border-subtle)',
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', overflow: 'hidden' }}>
      <PageHeader icon={SettingsIcon} title="Cài Đặt" />
      <div style={{ flex: 1, overflowY: 'auto', padding: 16 }}>
        <div style={{ maxWidth: 680, margin: '0 auto' }}>

          {/* Section 1: Chrome & Profile */}
          <div style={sectionStyle}>
            <div style={sectionHeaderStyle}>
              <Monitor size={16} style={{ color: 'var(--accent)' }} />
              Chrome & Profile
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Chrome Path</label>
              <div style={{ display: 'flex', gap: 8 }}>
                <div style={{ flex: 1 }}>
                  <Input
                    value={form.chrome_path || ''}
                    onChange={(e) => update('chrome_path', e.target.value)}
                    placeholder="C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe"
                  />
                </div>
                <Button variant="outline" size="sm" icon={FolderOpen} onClick={() => handleSelectFolder('chrome_path')}>
                  Chọn
                </Button>
              </div>
            </div>
            <div style={{ display: 'flex', gap: 12, ...fieldStyle }}>
              <div style={{ flex: 1 }}>
                <label style={labelStyle}>CDP Port</label>
                <Input
                  value={form.cdp_port || ''}
                  onChange={(e) => update('cdp_port', e.target.value)}
                  placeholder="9222"
                />
              </div>
              <div style={{ flex: 2 }}>
                <label style={labelStyle}>Profile Path</label>
                <div style={{ display: 'flex', gap: 8 }}>
                  <div style={{ flex: 1 }}>
                    <Input
                      value={form.profile_path || ''}
                      onChange={(e) => update('profile_path', e.target.value)}
                      placeholder="./chrome-profile"
                    />
                  </div>
                  <Button variant="outline" size="sm" icon={FolderOpen} onClick={() => handleSelectFolder('profile_path')}>
                    Chọn
                  </Button>
                </div>
              </div>
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Gmail Email</label>
              <Input
                value={form.gmail_email || ''}
                onChange={(e) => update('gmail_email', e.target.value)}
                placeholder="your@gmail.com"
              />
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Gmail Password</label>
              <div style={{ position: 'relative' }}>
                <Input
                  type={showPassword.gmail ? 'text' : 'password'}
                  value={form.gmail_password || ''}
                  onChange={(e) => update('gmail_password', e.target.value)}
                  placeholder="********"
                />
                <button
                  onClick={() => toggleShow('gmail')}
                  style={{
                    position: 'absolute',
                    right: 8,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    background: 'none',
                    border: 'none',
                    cursor: 'pointer',
                    color: 'var(--text-muted)',
                    padding: 4,
                  }}
                >
                  {showPassword.gmail ? <EyeOff size={14} /> : <Eye size={14} />}
                </button>
              </div>
            </div>
            <div style={rowStyle}>
              <Button variant="outline" size="sm" icon={FolderOpen} onClick={() => handleSelectFolder('profile_path')}>
                Mở Profile
              </Button>
              <Button variant="primary" size="sm" onClick={handleAutoLogin}>
                Tự Động Đăng Nhập
              </Button>
              <Button variant="danger" size="sm" onClick={async () => {
                try {
                  await saveFirst();
                  toast.info('Đang xóa profile Chrome...');
                  await callBinding(() => DeleteProfile(), undefined as void);
                  toast.success('Đã xóa profile — profile mới sẽ được tạo khi kết nối lại');
                } catch (e) {
                  toast.error('Lỗi xóa profile: ' + (e instanceof Error ? e.message : String(e)));
                }
              }}>
                Xóa Profile
              </Button>
              <Button variant="outline" size="sm" onClick={handleCheckConnection}>
                Kiểm tra kết nối
              </Button>
            </div>
            {/* === Kết nối Chrome === */}
            <div style={{
              marginTop: 12,
              padding: '12px',
              background: 'var(--accent-dim)',
              border: '1px solid rgba(47,129,247,0.3)',
              borderRadius: 8,
            }}>
              <div style={{ fontSize: 12, fontWeight: 600, color: 'var(--accent)', marginBottom: 8 }}>
                Kết nối Chrome & Google Flow
              </div>
              <div style={{ fontSize: 11, color: 'var(--text-secondary)', marginBottom: 10, lineHeight: 1.6 }}>
                Mở Chrome → truy cập Google Flow → capture cookies/tokens/WebSocket
              </div>
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                <Button variant="primary" size="sm" onClick={handleConnectChrome}>
                  Kết nối Chrome
                </Button>
                <Button variant="outline" size="sm" onClick={handleOpenLabs}>
                  Mở Google Labs
                </Button>
                <Button variant="success" size="sm" onClick={handleCaptureAPI}>
                  Bắt API
                </Button>
                <Button variant="outline" size="sm" onClick={async () => {
                  try {
                    const frames = await callBinding(() => GetWSFrames(), [] as any[]);
                    setWsData((prev: any) => ({ ...prev, wsFrames: frames }));
                    toast.success(`Lấy được ${(frames as any[])?.length || 0} WS frames`);
                  } catch (e) {
                    toast.error('Lỗi: ' + (e instanceof Error ? e.message : String(e)));
                  }
                }}>
                  Lấy WS Data
                </Button>
              </div>

              {/* WebSocket / Capture Data */}
              {wsData && (
                <div style={{ marginTop: 12 }}>
                  <div style={{ fontSize: 11, fontWeight: 600, color: '#3fb950', marginBottom: 6 }}>
                    ✓ Đã kết nối — Data:
                  </div>
                  <textarea
                    readOnly
                    value={JSON.stringify(wsData, null, 2)}
                    style={{
                      width: '100%',
                      height: 300,
                      background: '#0d1117',
                      color: '#c9d1d9',
                      border: '1px solid var(--border)',
                      borderRadius: 6,
                      padding: 8,
                      fontSize: 11,
                      fontFamily: 'monospace',
                      resize: 'vertical',
                    }}
                    onClick={(e) => (e.target as HTMLTextAreaElement).select()}
                  />
                  <div style={{ fontSize: 10, color: 'var(--text-muted)', marginTop: 4 }}>
                    Click để chọn tất cả → Ctrl+C để copy
                  </div>
                </div>
              )}
            </div>
          </div>

          {/* Section 2: Thong so van hanh */}
          <div style={sectionStyle}>
            <div style={sectionHeaderStyle}>
              <Gauge size={16} style={{ color: 'var(--accent)' }} />
              Thông số vận hành
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, ...fieldStyle }}>
              <div>
                <label style={labelStyle}>Số luồng</label>
                <Input
                  type="number"
                  value={form.threads || '1'}
                  onChange={(e) => update('threads', e.target.value)}
                  min="1" max="10"
                />
              </div>
              <div>
                <label style={labelStyle}>Delay giữa task (giây)</label>
                <Input
                  type="number"
                  value={form.delay || '2'}
                  onChange={(e) => update('delay', e.target.value)}
                />
              </div>
              <div>
                <label style={labelStyle}>Số lần retry</label>
                <Input
                  type="number"
                  value={form.retry || '3'}
                  onChange={(e) => update('retry', e.target.value)}
                />
              </div>
              <div>
                <label style={labelStyle}>Timeout (giây)</label>
                <Input
                  type="number"
                  value={form.timeout || '300'}
                  onChange={(e) => update('timeout', e.target.value)}
                />
              </div>
            </div>
            <div style={toggleRowStyle}>
              <span style={{ fontSize: 13, color: 'var(--text-primary)' }}>
                Xóa cache sau mỗi task
              </span>
              <Toggle
                checked={form.clear_cache === 'true'}
                onChange={(v) => update('clear_cache', v ? 'true' : 'false')}
              />
            </div>
          </div>

          {/* Section 3: Captcha */}
          <div style={sectionStyle}>
            <div style={sectionHeaderStyle}>
              <ShieldCheck size={16} style={{ color: 'var(--accent)' }} />
              Tự động giải CAPTCHA
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Dịch vụ</label>
              <CustomDropdown
                value={form.captcha_service || 'capsolver'}
                options={[
                  { value: 'omocaptcha', label: 'omoCaptcha' },
                  { value: 'capsolver', label: 'Capsolver' },
                  { value: '2captcha', label: '2Captcha' },
                  { value: 'anticaptcha', label: 'Anti-Captcha' },
                  { value: 'deathbycaptcha', label: 'DeathByCaptcha' },
                ]}
                onChange={(v) => update('captcha_service', v)}
              />
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>API Key</label>
              <div style={{ position: 'relative' }}>
                <Input
                  type={showPassword.captcha ? 'text' : 'password'}
                  value={form.captcha_api_key || ''}
                  onChange={(e) => update('captcha_api_key', e.target.value)}
                  placeholder="Nhập API key..."
                />
                <button
                  onClick={() => toggleShow('captcha')}
                  style={{
                    position: 'absolute',
                    right: 8,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    background: 'none',
                    border: 'none',
                    cursor: 'pointer',
                    color: 'var(--text-muted)',
                    padding: 4,
                  }}
                >
                  {showPassword.captcha ? <EyeOff size={14} /> : <Eye size={14} />}
                </button>
              </div>
            </div>
            <div style={{ marginBottom: 12 }}>
              <Button variant="outline" size="sm" onClick={handleCheckCaptchaBalance}>
                Kiểm tra & Xem số dư
              </Button>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, ...fieldStyle }}>
              <div>
                <label style={labelStyle}>Số lần retry</label>
                <Input
                  type="number"
                  value={form.captcha_retry || '3'}
                  onChange={(e) => update('captcha_retry', e.target.value)}
                />
              </div>
              <div>
                <label style={labelStyle}>Timeout (giây)</label>
                <Input
                  type="number"
                  value={form.captcha_timeout || '120'}
                  onChange={(e) => update('captcha_timeout', e.target.value)}
                />
              </div>
            </div>
            <div style={toggleRowStyle}>
              <span style={{ fontSize: 13, color: 'var(--text-primary)' }}>
                Fallback giải tay nếu auto thất bại
              </span>
              <Toggle
                checked={form.captcha_fallback === 'true'}
                onChange={(v) => update('captcha_fallback', v ? 'true' : 'false')}
              />
            </div>
            <div style={{ ...toggleRowStyle, borderBottom: 'none' }}>
              <span style={{ fontSize: 13, color: 'var(--text-primary)' }}>
                Hiện thông báo khi đang giải
              </span>
              <Toggle
                checked={form.captcha_notify === 'true'}
                onChange={(v) => update('captcha_notify', v ? 'true' : 'false')}
              />
            </div>
          </div>

          {/* Section 4: AI Config */}
          <div style={sectionStyle}>
            <div style={sectionHeaderStyle}>
              <Brain size={16} style={{ color: 'var(--accent)' }} />
              AI Config
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Gemini API Key</label>
              <div style={{ position: 'relative' }}>
                <Input
                  type={showPassword.gemini ? 'text' : 'password'}
                  value={form.gemini_api_key || ''}
                  onChange={(e) => update('gemini_api_key', e.target.value)}
                  placeholder="Nhập Gemini API key..."
                />
                <button
                  onClick={() => toggleShow('gemini')}
                  style={{
                    position: 'absolute',
                    right: 8,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    background: 'none',
                    border: 'none',
                    cursor: 'pointer',
                    color: 'var(--text-muted)',
                    padding: 4,
                  }}
                >
                  {showPassword.gemini ? <EyeOff size={14} /> : <Eye size={14} />}
                </button>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, ...fieldStyle }}>
              <div>
                <label style={labelStyle}>Model Video</label>
                <CustomDropdown
                  value={form.model_video || 'veo-2'}
                  options={[
                    { value: 'veo-3', label: 'Veo 3' },
                    { value: 'veo-2', label: 'Veo 2' },
                  ]}
                  onChange={(v) => update('model_video', v)}
                />
              </div>
              <div>
                <label style={labelStyle}>Model Ảnh</label>
                <CustomDropdown
                  value={form.model_image || 'imagen-3'}
                  options={[
                    { value: 'imagen-3', label: 'Imagen 3' },
                    { value: 'imagen-2', label: 'Imagen 2' },
                  ]}
                  onChange={(v) => update('model_image', v)}
                />
              </div>
              <div>
                <label style={labelStyle}>Resolution</label>
                <CustomDropdown
                  value={form.resolution || '1080p'}
                  options={[
                    { value: '1080p', label: '1080p' },
                    { value: '720p', label: '720p' },
                    { value: '4k', label: '4K' },
                  ]}
                  onChange={(v) => update('resolution', v)}
                />
              </div>
              <div>
                <label style={labelStyle}>Aspect Ratio</label>
                <CustomDropdown
                  value={form.aspect_ratio || '16:9'}
                  options={[
                    { value: '16:9', label: '16:9' },
                    { value: '9:16', label: '9:16' },
                    { value: '1:1', label: '1:1' },
                    { value: '4:3', label: '4:3' },
                  ]}
                  onChange={(v) => update('aspect_ratio', v)}
                />
              </div>
            </div>
          </div>

          {/* Section 5: Output */}
          <div style={sectionStyle}>
            <div style={sectionHeaderStyle}>
              <FolderOpen size={16} style={{ color: 'var(--accent)' }} />
              Thư mục lưu file
            </div>
            <div style={fieldStyle}>
              <label style={labelStyle}>Output Path</label>
              <div style={{ display: 'flex', gap: 8 }}>
                <div style={{ flex: 1 }}>
                  <Input
                    value={form.output_path || ''}
                    onChange={(e) => update('output_path', e.target.value)}
                    placeholder="./output"
                  />
                </div>
                <Button variant="outline" size="sm" icon={FolderOpen} onClick={() => handleSelectFolder('output_path')}>
                  Chọn thư mục
                </Button>
              </div>
            </div>
          </div>

          {/* Save button */}
          <button
            onClick={handleSave}
            style={{
              width: '100%',
              height: 38,
              background: 'var(--accent)',
              color: 'white',
              border: 'none',
              borderRadius: 6,
              fontSize: 13,
              fontWeight: 600,
              cursor: 'pointer',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 6,
              marginBottom: 24,
            }}
          >
            <Save size={14} />
            Lưu cấu hình
          </button>
        </div>
      </div>
    </div>
  );
}

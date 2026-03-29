import React, { Component, Suspense } from 'react';
import { AlertTriangle } from 'lucide-react';
import { useAppStore, type PageId } from '../../stores/useAppStore';

const ImagePrompt = React.lazy(() => import('../../pages/ImagePrompt'));
const ImageReference = React.lazy(() => import('../../pages/ImageReference'));
const TextToVideo = React.lazy(() => import('../../pages/TextToVideo'));
const ImageToVideo = React.lazy(() => import('../../pages/ImageToVideo'));
const StartEndFrame = React.lazy(() => import('../../pages/StartEndFrame'));
const CharacterSync = React.lazy(() => import('../../pages/CharacterSync'));
const LibraryPage = React.lazy(() => import('../../pages/Library'));
const Dashboard = React.lazy(() => import('../../pages/Dashboard'));
const SettingsPage = React.lazy(() => import('../../pages/Settings'));

const pageMap: Record<PageId, React.LazyExoticComponent<React.ComponentType>> = {
  'image-prompt': ImagePrompt,
  'image-reference': ImageReference,
  'text-to-video': TextToVideo,
  'image-to-video-single': ImageToVideo,
  'image-to-video-sef': StartEndFrame,
  'character-sync': CharacterSync,
  library: LibraryPage,
  dashboard: Dashboard,
  settings: SettingsPage,
};

function LoadingSpinner() {
  return (
    <div
      style={{
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        flex: 1,
        height: '100%',
      }}
    >
      <div
        className="animate-spin"
        style={{
          width: 24,
          height: 24,
          border: '2px solid var(--border)',
          borderTopColor: 'var(--accent)',
          borderRadius: '50%',
        }}
      />
    </div>
  );
}

class ErrorBoundary extends Component<
  { children: React.ReactNode; onReset?: () => void },
  { error: Error | null }
> {
  state = { error: null as Error | null };

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  render() {
    if (this.state.error) {
      return (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', flex: 1, gap: 12, color: 'var(--text-muted)' }}>
          <AlertTriangle size={32} style={{ color: 'var(--orange)' }} />
          <span style={{ fontSize: 14 }}>Đã xảy ra lỗi</span>
          <span style={{ fontSize: 12, color: 'var(--text-muted)', maxWidth: 400, textAlign: 'center' }}>{this.state.error.message}</span>
          <button
            onClick={() => this.setState({ error: null })}
            style={{ marginTop: 8, padding: '6px 16px', borderRadius: 6, border: '1px solid var(--border)', background: 'var(--bg-card)', color: 'var(--text-primary)', cursor: 'pointer', fontSize: 13 }}
          >
            Thử lại
          </button>
        </div>
      );
    }
    return this.props.children;
  }
}

// Keep all visited pages mounted to preserve state (logs, tasks, running status)
const visitedPages = new Set<PageId>();

export default function MainContent() {
  const activePage = useAppStore((s) => s.activePage);
  visitedPages.add(activePage);

  return (
    <div style={{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column', position: 'relative' }}>
      {(Object.entries(pageMap) as [PageId, React.LazyExoticComponent<React.ComponentType>][]).map(([pageId, PageComponent]) => {
        const isActive = pageId === activePage;
        const wasVisited = visitedPages.has(pageId);
        if (!wasVisited) return null;
        return (
          <div
            key={pageId}
            style={{
              display: isActive ? 'flex' : 'none',
              flexDirection: 'column',
              flex: 1,
              overflow: 'hidden',
            }}
          >
            <ErrorBoundary>
              <Suspense fallback={<LoadingSpinner />}>
                <PageComponent />
              </Suspense>
            </ErrorBoundary>
          </div>
        );
      })}
    </div>
  );
}

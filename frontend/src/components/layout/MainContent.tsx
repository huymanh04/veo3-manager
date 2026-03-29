import React, { Suspense } from 'react';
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

export default function MainContent() {
  const activePage = useAppStore((s) => s.activePage);
  const PageComponent = pageMap[activePage];

  return (
    <div style={{ flex: 1, overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
      <Suspense fallback={<LoadingSpinner />}>
        {PageComponent ? <PageComponent /> : <LoadingSpinner />}
      </Suspense>
    </div>
  );
}

import TitleBar from './components/layout/TitleBar';
import Sidebar from './components/layout/Sidebar';
import MainContent from './components/layout/MainContent';
import { Toaster } from 'sonner';
import './globals.css';

function App() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100vh' }}>
      <TitleBar />
      <div style={{ display: 'flex', flex: 1, overflow: 'hidden' }}>
        <Sidebar />
        <MainContent />
      </div>
      <Toaster position="bottom-right" theme="dark" richColors />
    </div>
  );
}

export default App;

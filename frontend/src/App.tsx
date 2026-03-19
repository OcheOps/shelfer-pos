import { useState, useEffect } from 'react';
import { GetSetupState, GetNetworkState, GetSession } from '../wailsjs/go/main/App';
import Login from './pages/Login';
import BranchSelect from './pages/BranchSelect';
import DeviceSetup from './pages/DeviceSetup';
import POS from './pages/POS';
import SalesHistory from './pages/SalesHistory';
import SyncStatus from './pages/SyncStatus';
import Settings from './pages/Settings';
import Manager from './pages/Manager';
import './App.css';

type Page = 'pos' | 'sales' | 'sync' | 'settings' | 'manager';
type Phase = 'loading' | 'login' | 'branch' | 'setup' | 'ready';

function App() {
  const [phase, setPhase] = useState<Phase>('loading');
  const [page, setPage] = useState<Page>('pos');
  const [netStatus, setNetStatus] = useState('synced');
  const [pendingCount, setPendingCount] = useState(0);
  const [role, setRole] = useState('');

  const checkSetup = async () => {
    try {
      const state = await GetSetupState();
      if (!state.is_logged_in) { setPhase('login'); return; }
      if (state.needs_branch_select) { setPhase('branch'); return; }
      if (state.needs_device_setup) { setPhase('setup'); return; }
      setPhase('ready');
      const sess = await GetSession();
      setRole(sess?.user_role || '');
    } catch { setPhase('login'); }
  };

  useEffect(() => { checkSetup(); }, []);

  useEffect(() => {
    if (phase !== 'ready') return;
    const poll = () => { GetNetworkState().then(ns => { setNetStatus(ns.status); setPendingCount(ns.pending_sync); }).catch(() => {}); };
    poll(); const t = setInterval(poll, 15000); return () => clearInterval(t);
  }, [phase]);

  if (phase === 'loading') return <div className="loading">Loading...</div>;
  if (phase === 'login') return <Login onSuccess={() => checkSetup()} />;
  if (phase === 'branch') return <BranchSelect onComplete={() => checkSetup()} onBack={() => setPhase('login')} />;
  if (phase === 'setup') return <DeviceSetup onComplete={() => setPhase('ready')} onBack={() => setPhase('login')} />;

  const isOwner = role === 'owner';
  const isManager = role === 'owner' || role === 'branch_manager';
  const isCashier = role === 'cashier';

  const colors: Record<string, string> = { synced: '#059669', pending: '#d97706', offline: '#6b7280', error: '#dc2626', auth_expired: '#dc2626' };
  const labels: Record<string, string> = { synced: '● Online', pending: `● ${pendingCount} pending`, offline: '○ Offline', error: '● Sync error', auth_expired: '● Auth expired' };

  return (
    <div className="app-shell">
      <nav className="sidebar">
        <div className="sidebar-brand">Shelfer POS</div>
        <button className={`nav-btn ${page === 'pos' ? 'active' : ''}`} onClick={() => setPage('pos')}>💰 Checkout</button>
        <button className={`nav-btn ${page === 'sales' ? 'active' : ''}`} onClick={() => setPage('sales')}>📋 Sales</button>
        {isManager && <button className={`nav-btn ${page === 'manager' ? 'active' : ''}`} onClick={() => setPage('manager')}>📊 Manager</button>}
        {!isCashier && <button className={`nav-btn ${page === 'sync' ? 'active' : ''}`} onClick={() => setPage('sync')}>🔄 Sync</button>}
        <button className={`nav-btn ${page === 'settings' ? 'active' : ''}`} onClick={() => setPage('settings')}>⚙️ Settings</button>
        <div style={{ flex: 1 }} />
        <div className="net-indicator" style={{ color: colors[netStatus] || '#6b7280' }}>{labels[netStatus] || netStatus}</div>
      </nav>
      <main className="main-content">
        {page === 'pos' && <POS />}
        {page === 'sales' && <SalesHistory />}
        {page === 'manager' && isManager && <Manager />}
        {page === 'sync' && !isCashier && <SyncStatus />}
        {page === 'settings' && <Settings onLogout={() => { setPhase('login'); setPage('pos'); }} />}
      </main>
    </div>
  );
}

export default App;

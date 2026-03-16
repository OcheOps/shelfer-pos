import { useState, useEffect } from 'react';
import { GetDeviceInfo, Logout, RefreshCatalogAndStock } from '../../wailsjs/go/main/App';

interface DeviceInfoData {
  user_name: string; user_role: string; tenant_name: string;
  branch_name: string; device_code: string; device_id: string;
  backend_url: string; app_version: string;
  is_device_registered: boolean; product_count: number; stock_synced: boolean;
}

interface Props { onLogout: () => void; }

export default function Settings({ onLogout }: Props) {
  const [info, setInfo] = useState<DeviceInfoData | null>(null);
  const [refreshMsg, setRefreshMsg] = useState('');
  const [refreshing, setRefreshing] = useState(false);

  const load = () => GetDeviceInfo().then(setInfo);
  useEffect(() => { load(); }, []);

  const handleLogout = () => { Logout(); onLogout(); };

  const handleRefresh = async () => {
    setRefreshing(true);
    setRefreshMsg('');
    try {
      const msg = await RefreshCatalogAndStock();
      setRefreshMsg(msg);
      load();
    } catch (err: any) {
      setRefreshMsg(typeof err === 'string' ? err : 'Refresh failed');
    } finally {
      setRefreshing(false);
    }
  };

  if (!info) return null;

  return (
    <div>
      <div className="page-header"><h1>Settings</h1><p>Device and account information</p></div>

      <div className="settings-section">
        <h3 style={{ marginBottom: 12, fontSize: 15 }}>Account</h3>
        <div className="settings-row"><span className="settings-label">User</span><span className="settings-value">{info.user_name}</span></div>
        <div className="settings-row"><span className="settings-label">Role</span><span className="settings-value" style={{ textTransform: 'capitalize' }}>{info.user_role.replace('_', ' ')}</span></div>
        <div className="settings-row"><span className="settings-label">Tenant</span><span className="settings-value">{info.tenant_name}</span></div>
        <div className="settings-row"><span className="settings-label">Branch</span><span className="settings-value">{info.branch_name}</span></div>
      </div>

      <div className="settings-section">
        <h3 style={{ marginBottom: 12, fontSize: 15 }}>Device</h3>
        <div className="settings-row"><span className="settings-label">Device Code</span><span className="settings-value" style={{ fontFamily: 'monospace' }}>{info.device_code}</span></div>
        <div className="settings-row"><span className="settings-label">Device ID</span><span className="settings-value" style={{ fontFamily: 'monospace', fontSize: 11 }}>{info.device_id}</span></div>
        <div className="settings-row"><span className="settings-label">Registered</span><span className="settings-value">{info.is_device_registered ? <span className="badge badge-green">Yes</span> : <span className="badge badge-red">No</span>}</span></div>
        <div className="settings-row"><span className="settings-label">Backend URL</span><span className="settings-value">{info.backend_url}</span></div>
        <div className="settings-row"><span className="settings-label">App Version</span><span className="settings-value">{info.app_version}</span></div>
      </div>

      <div className="settings-section">
        <h3 style={{ marginBottom: 12, fontSize: 15 }}>Data</h3>
        <div className="settings-row"><span className="settings-label">Local Products</span><span className="settings-value">{info.product_count}</span></div>
        <div className="settings-row"><span className="settings-label">Stock Synced</span><span className="settings-value">{info.stock_synced ? <span className="badge badge-green">Yes</span> : <span className="badge badge-yellow">No</span>}</span></div>
      </div>

      <div className="settings-section" style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
        <button className="btn-outline" onClick={handleRefresh} disabled={refreshing}>{refreshing ? 'Syncing...' : 'Refresh Catalog & Stock'}</button>
        <button className="btn-danger" onClick={handleLogout}>Logout</button>
        {refreshMsg && <div style={{ fontSize: 13, color: '#059669', width: '100%' }}>{refreshMsg}</div>}
      </div>
    </div>
  );
}

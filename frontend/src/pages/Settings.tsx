import { useState, useEffect } from 'react';
import { GetDeviceInfo, Logout, RefreshCatalogAndStock, ResetDevice, GetStrictStockMode, SetStrictStockMode, GetLowStock, SearchStock } from '../../wailsjs/go/main/App';

interface DeviceInfoData {
  user_name: string; user_role: string; tenant_name: string; branch_name: string;
  device_code: string; device_id: string; backend_url: string; app_version: string;
  is_device_registered: boolean; product_count: number; stock_synced: boolean; strict_stock_mode: boolean;
}
interface LowStockItem { product_name: string; sku: string; quantity_on_hand: number; reorder_level: number; }
interface StockResult { name: string; sku: string; barcode: string; price: number; quantity_on_hand: number; reorder_level: number; }

interface Props { onLogout: () => void; }

export default function Settings({ onLogout }: Props) {
  const [info, setInfo] = useState<DeviceInfoData | null>(null);
  const [refreshMsg, setRefreshMsg] = useState('');
  const [refreshing, setRefreshing] = useState(false);
  const [tab, setTab] = useState<'info' | 'stock'>('info');
  const [lowStock, setLowStock] = useState<LowStockItem[]>([]);
  const [stockQuery, setStockQuery] = useState('');
  const [stockResults, setStockResults] = useState<StockResult[]>([]);
  const [strict, setStrict] = useState(true);

  const load = () => { GetDeviceInfo().then(setInfo); GetStrictStockMode().then(setStrict); };
  useEffect(() => { load(); GetLowStock().then(setLowStock); }, []);

  const handleLogout = () => { Logout(); onLogout(); };
  const handleRefresh = async () => {
    setRefreshing(true); setRefreshMsg('');
    try { setRefreshMsg(await RefreshCatalogAndStock()); load(); } catch (e: any) { setRefreshMsg(String(e)); }
    finally { setRefreshing(false); }
  };
  const handleResetDevice = () => { if (confirm('Reset device? You will need to re-setup.')) { ResetDevice(); onLogout(); } };
  const handleStrictToggle = async () => { const next = !strict; await SetStrictStockMode(next); setStrict(next); };
  const handleStockSearch = async (q: string) => { setStockQuery(q); if (q.length >= 2) setStockResults(await SearchStock(q) || []); else setStockResults([]); };

  if (!info) return null;

  return (
    <div>
      <div className="page-header"><h1>Settings</h1></div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        <button className={`pay-btn ${tab === 'info' ? 'active' : ''}`} onClick={() => setTab('info')}>Device & Account</button>
        <button className={`pay-btn ${tab === 'stock' ? 'active' : ''}`} onClick={() => setTab('stock')}>Stock Lookup</button>
      </div>

      {tab === 'info' && <>
        <div className="settings-section">
          <h3 style={{ marginBottom: 12, fontSize: 15 }}>Account</h3>
          <div className="settings-row"><span className="settings-label">User</span><span className="settings-value">{info.user_name}</span></div>
          <div className="settings-row"><span className="settings-label">Role</span><span className="settings-value" style={{ textTransform: 'capitalize' }}>{info.user_role.replace('_', ' ')}</span></div>
          <div className="settings-row"><span className="settings-label">Tenant</span><span className="settings-value">{info.tenant_name}</span></div>
          <div className="settings-row"><span className="settings-label">Branch</span><span className="settings-value">{info.branch_name}</span></div>
        </div>
        <div className="settings-section">
          <h3 style={{ marginBottom: 12, fontSize: 15 }}>Device</h3>
          <div className="settings-row"><span className="settings-label">Code</span><span className="settings-value" style={{ fontFamily: 'monospace' }}>{info.device_code}</span></div>
          <div className="settings-row"><span className="settings-label">ID</span><span className="settings-value" style={{ fontFamily: 'monospace', fontSize: 11 }}>{info.device_id}</span></div>
          <div className="settings-row"><span className="settings-label">Registered</span><span className="settings-value">{info.is_device_registered ? <span className="badge badge-green">Yes</span> : <span className="badge badge-red">No</span>}</span></div>
          <div className="settings-row"><span className="settings-label">Backend</span><span className="settings-value">{info.backend_url}</span></div>
          <div className="settings-row"><span className="settings-label">Version</span><span className="settings-value">{info.app_version}</span></div>
        </div>
        <div className="settings-section">
          <h3 style={{ marginBottom: 12, fontSize: 15 }}>Data & Config</h3>
          <div className="settings-row"><span className="settings-label">Products</span><span className="settings-value">{info.product_count}</span></div>
          <div className="settings-row"><span className="settings-label">Stock Synced</span><span className="settings-value">{info.stock_synced ? <span className="badge badge-green">Yes</span> : <span className="badge badge-yellow">No</span>}</span></div>
          <div className="settings-row">
            <span className="settings-label">Strict Stock Mode</span>
            <button className={`pay-btn ${strict ? 'active' : ''}`} style={{ fontSize: 12, padding: '4px 12px' }} onClick={handleStrictToggle}>{strict ? 'ON' : 'OFF'}</button>
          </div>
          <div style={{ fontSize: 11, color: '#9ca3af', marginTop: 4 }}>When on, sales blocked if stock insufficient.</div>
        </div>
        <div className="settings-section" style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
          <button className="btn-outline" onClick={handleRefresh} disabled={refreshing}>{refreshing ? 'Syncing...' : 'Refresh Catalog & Stock'}</button>
          <button className="btn-outline" style={{ color: '#d97706' }} onClick={handleResetDevice}>Reset Device</button>
          <button className="btn-danger" onClick={handleLogout}>Logout</button>
          {refreshMsg && <div style={{ fontSize: 13, color: '#059669', width: '100%' }}>{refreshMsg}</div>}
        </div>
      </>}

      {tab === 'stock' && <>
        <input className="search-input" style={{ maxWidth: 400, marginBottom: 12 }} placeholder="Search product stock..." value={stockQuery} onChange={e => handleStockSearch(e.target.value)} autoFocus />
        {stockResults.length > 0 && (
          <table><thead><tr><th>Product</th><th>SKU</th><th>Price</th><th>Stock</th><th>Reorder</th></tr></thead>
            <tbody>{stockResults.map((r, i) => (
              <tr key={i}><td>{r.name}</td><td style={{ fontFamily: 'monospace' }}>{r.sku}</td><td>₦{r.price.toLocaleString()}</td>
                <td style={{ fontWeight: 600, color: r.quantity_on_hand <= r.reorder_level ? '#dc2626' : undefined }}>{r.quantity_on_hand}</td><td>{r.reorder_level}</td></tr>
            ))}</tbody></table>
        )}
        {lowStock.length > 0 && <div style={{ marginTop: 20 }}><h3 style={{ marginBottom: 8, fontSize: 15 }}>⚠️ Low Stock</h3>
          <table><thead><tr><th>Product</th><th>SKU</th><th>On Hand</th><th>Reorder</th></tr></thead>
            <tbody>{lowStock.map((it, i) => (
              <tr key={i}><td>{it.product_name}</td><td style={{ fontFamily: 'monospace' }}>{it.sku}</td>
                <td style={{ fontWeight: 600, color: '#dc2626' }}>{it.quantity_on_hand}</td><td>{it.reorder_level}</td></tr>
            ))}</tbody></table></div>}
      </>}
    </div>
  );
}

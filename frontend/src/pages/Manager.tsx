import { useState, useEffect } from 'react';
import { GetDailySummary, GetLowStock, GetActiveShift, OpenShift, CloseShift, GetRecentShifts } from '../../wailsjs/go/main/App';

interface DaySummary { date: string; total_sales: number; total_revenue: number; cash_sales: number; card_sales: number; mobile_sales: number; }
interface LowStockItem { product_name: string; sku: string; quantity_on_hand: number; reorder_level: number; }
interface Shift { id: string; cashier_name: string; opened_at: string; closed_at?: string; opening_cash: number; closing_cash: number; total_sales: number; sale_count: number; cash_difference: number; notes: string; status: string; }

function fmt(n: number) { return '₦' + n.toLocaleString('en-NG', { minimumFractionDigits: 0 }); }

export default function Manager() {
  const [tab, setTab] = useState<'summary' | 'shifts' | 'stock'>('summary');
  const [summary, setSummary] = useState<DaySummary[]>([]);
  const [lowStock, setLowStock] = useState<LowStockItem[]>([]);
  const [activeShift, setActiveShift] = useState<Shift | null>(null);
  const [shifts, setShifts] = useState<Shift[]>([]);
  const [openCash, setOpenCash] = useState('');
  const [closeCash, setCloseCash] = useState('');
  const [closeNotes, setCloseNotes] = useState('');
  const [msg, setMsg] = useState('');

  const load = () => {
    GetDailySummary(14).then(setSummary);
    GetLowStock().then(setLowStock);
    GetActiveShift().then(s => setActiveShift(s?.id ? s as Shift : null));
    GetRecentShifts().then(setShifts);
  };
  useEffect(() => { load(); }, []);

  const handleOpenShift = async () => {
    setMsg('');
    try { await OpenShift(parseFloat(openCash) || 0); setOpenCash(''); load(); setMsg('Shift opened'); } catch (e: any) { setMsg(String(e)); }
  };
  const handleCloseShift = async () => {
    setMsg('');
    try { await CloseShift(parseFloat(closeCash) || 0, closeNotes); setCloseCash(''); setCloseNotes(''); load(); setMsg('Shift closed'); } catch (e: any) { setMsg(String(e)); }
  };

  return (
    <div>
      <div className="page-header"><h1>Manager</h1><p>Branch operations overview</p></div>
      <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        <button className={`pay-btn ${tab === 'summary' ? 'active' : ''}`} onClick={() => setTab('summary')}>Daily Summary</button>
        <button className={`pay-btn ${tab === 'shifts' ? 'active' : ''}`} onClick={() => setTab('shifts')}>Shifts</button>
        <button className={`pay-btn ${tab === 'stock' ? 'active' : ''}`} onClick={() => setTab('stock')}>Low Stock</button>
      </div>

      {tab === 'summary' && (
        <div>
          {summary.length === 0 ? <div style={{ padding: 40, textAlign: 'center', color: '#9ca3af' }}>No sales data</div> : (
            <table>
              <thead><tr><th>Date</th><th>Sales</th><th>Revenue</th><th>Cash</th><th>Card</th><th>Mobile</th></tr></thead>
              <tbody>{summary.map(d => (
                <tr key={d.date}><td>{d.date}</td><td>{d.total_sales}</td><td style={{ fontWeight: 600 }}>{fmt(d.total_revenue)}</td>
                  <td>{fmt(d.cash_sales)}</td><td>{fmt(d.card_sales)}</td><td>{fmt(d.mobile_sales)}</td></tr>
              ))}</tbody>
            </table>
          )}
        </div>
      )}

      {tab === 'shifts' && (
        <div>
          {msg && <div style={{ padding: 8, marginBottom: 12, borderRadius: 6, background: '#d1fae5', color: '#065f46', fontSize: 13 }}>{msg}</div>}
          {!activeShift ? (
            <div className="settings-section">
              <h3 style={{ fontSize: 15, marginBottom: 12 }}>Open New Shift</h3>
              <div className="form-group"><label>Opening Cash</label><input type="number" value={openCash} onChange={e => setOpenCash(e.target.value)} placeholder="0" style={{ width: 200, padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 6 }} /></div>
              <button className="btn-primary" style={{ width: 'auto', padding: '8px 24px', marginTop: 8 }} onClick={handleOpenShift}>Open Shift</button>
            </div>
          ) : (
            <div className="settings-section">
              <h3 style={{ fontSize: 15, marginBottom: 12 }}>Active Shift</h3>
              <div className="settings-row"><span className="settings-label">Cashier</span><span className="settings-value">{activeShift.cashier_name}</span></div>
              <div className="settings-row"><span className="settings-label">Opened</span><span className="settings-value">{new Date(activeShift.opened_at).toLocaleString()}</span></div>
              <div className="settings-row"><span className="settings-label">Opening Cash</span><span className="settings-value">{fmt(activeShift.opening_cash)}</span></div>
              <div style={{ marginTop: 12 }}>
                <div className="form-group"><label>Closing Cash</label><input type="number" value={closeCash} onChange={e => setCloseCash(e.target.value)} placeholder="0" style={{ width: 200, padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 6 }} /></div>
                <div className="form-group"><label>Notes</label><input value={closeNotes} onChange={e => setCloseNotes(e.target.value)} placeholder="Optional" style={{ width: 300, padding: '8px 12px', border: '1px solid #d1d5db', borderRadius: 6 }} /></div>
                <button className="btn-danger" style={{ marginTop: 8 }} onClick={handleCloseShift}>Close Shift</button>
              </div>
            </div>
          )}
          {shifts.length > 0 && (
            <div style={{ marginTop: 20 }}>
              <h3 style={{ fontSize: 15, marginBottom: 8 }}>Recent Shifts</h3>
              <table>
                <thead><tr><th>Cashier</th><th>Opened</th><th>Closed</th><th>Sales</th><th>Revenue</th><th>Difference</th><th>Status</th></tr></thead>
                <tbody>{shifts.map(s => (
                  <tr key={s.id}>
                    <td>{s.cashier_name}</td><td style={{ fontSize: 12 }}>{new Date(s.opened_at).toLocaleString()}</td>
                    <td style={{ fontSize: 12 }}>{s.closed_at ? new Date(s.closed_at).toLocaleString() : '-'}</td>
                    <td>{s.sale_count}</td><td>{fmt(s.total_sales)}</td>
                    <td style={{ color: s.cash_difference < 0 ? '#dc2626' : '#059669' }}>{fmt(s.cash_difference)}</td>
                    <td><span className={`badge ${s.status === 'open' ? 'badge-green' : 'badge-gray'}`}>{s.status}</span></td>
                  </tr>
                ))}</tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {tab === 'stock' && (
        <div>
          {lowStock.length === 0 ? <div style={{ padding: 40, textAlign: 'center', color: '#9ca3af' }}>No low stock items</div> : (
            <table>
              <thead><tr><th>Product</th><th>SKU</th><th>On Hand</th><th>Reorder Level</th></tr></thead>
              <tbody>{lowStock.map((it, i) => (
                <tr key={i}><td>{it.product_name}</td><td style={{ fontFamily: 'monospace' }}>{it.sku}</td>
                  <td style={{ fontWeight: 600, color: '#dc2626' }}>{it.quantity_on_hand}</td><td>{it.reorder_level}</td></tr>
              ))}</tbody>
            </table>
          )}
        </div>
      )}
    </div>
  );
}

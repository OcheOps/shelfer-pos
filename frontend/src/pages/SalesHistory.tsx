import { useState, useEffect } from 'react';
import { GetRecentSales, GetSaleItems, FormatReceiptText } from '../../wailsjs/go/main/App';

interface Sale { id: string; external_ref: string; total_amount: number; payment_method: string; status: string; sold_at: string; sync_status: string; }
interface SaleItem { product_name: string; quantity: number; unit_price: number; line_total: number; }

function fmt(n: number) { return '₦' + n.toLocaleString('en-NG'); }

const syncBadge = (s: string) => {
  if (s === 'synced') return 'badge badge-green';
  if (s === 'pending') return 'badge badge-yellow';
  if (s === 'failed') return 'badge badge-red';
  return 'badge badge-gray';
};

export default function SalesHistory() {
  const [sales, setSales] = useState<Sale[]>([]);
  const [selected, setSelected] = useState<Sale | null>(null);
  const [items, setItems] = useState<SaleItem[]>([]);

  const load = () => GetRecentSales().then(setSales);
  useEffect(() => { load(); }, []);

  const viewDetail = async (sale: Sale) => {
    setSelected(sale);
    const result = await GetSaleItems(sale.id);
    setItems(result || []);
  };

  const handlePrint = async (saleId: string) => {
    const text = await FormatReceiptText(saleId);
    if (text) {
      const win = window.open('', '_blank', 'width=420,height=600');
      if (win) { win.document.write(`<pre style="font-family:'Courier New',monospace;font-size:11px;padding:10px">${text}</pre>`); win.document.close(); setTimeout(() => win.print(), 200); }
    }
  };

  return (
    <div>
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div><h1>Sales History</h1><p>Recent transactions</p></div>
        <button className="btn-outline" onClick={load}>Refresh</button>
      </div>
      <table>
        <thead><tr><th>Reference</th><th>Amount</th><th>Payment</th><th>Sync</th><th>Time</th><th></th></tr></thead>
        <tbody>
          {sales.map(s => (
            <tr key={s.id}>
              <td style={{ fontFamily: 'monospace' }}>{s.external_ref}</td>
              <td style={{ fontWeight: 600 }}>{fmt(s.total_amount)}</td>
              <td><span className="badge badge-gray" style={{ textTransform: 'capitalize' }}>{s.payment_method}</span></td>
              <td><span className={syncBadge(s.sync_status)}>{s.sync_status}</span></td>
              <td>{new Date(s.sold_at).toLocaleString()}</td>
              <td>
                <button className="btn-outline" style={{ marginRight: 4 }} onClick={() => viewDetail(s)}>View</button>
                <button className="btn-outline" onClick={() => handlePrint(s.id)}>🖨</button>
              </td>
            </tr>
          ))}
          {sales.length === 0 && <tr><td colSpan={6} style={{ textAlign: 'center', padding: 40, color: '#9ca3af' }}>No sales yet</td></tr>}
        </tbody>
      </table>

      {selected && (
        <div className="success-overlay" onClick={() => setSelected(null)}>
          <div className="success-card" onClick={e => e.stopPropagation()} style={{ textAlign: 'left', width: 450 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start', marginBottom: 12 }}>
              <div>
                <h2 style={{ fontSize: 18 }}>{selected.external_ref}</h2>
                <p style={{ color: '#6b7280', fontSize: 13 }}>{new Date(selected.sold_at).toLocaleString()}</p>
              </div>
              <span className={syncBadge(selected.sync_status)}>{selected.sync_status}</span>
            </div>
            <table>
              <thead><tr><th>Product</th><th>Qty</th><th>Price</th><th>Total</th></tr></thead>
              <tbody>
                {items.map((item, i) => <tr key={i}><td>{item.product_name}</td><td>{item.quantity}</td><td>{fmt(item.unit_price)}</td><td>{fmt(item.line_total)}</td></tr>)}
              </tbody>
            </table>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 12, paddingTop: 12, borderTop: '2px solid #111' }}>
              <span style={{ fontSize: 18, fontWeight: 700 }}>Total: {fmt(selected.total_amount)}</span>
              <div style={{ display: 'flex', gap: 8 }}>
                <button className="btn-outline" onClick={() => handlePrint(selected.id)}>🖨 Print</button>
                <button className="btn-outline" onClick={() => setSelected(null)}>Close</button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

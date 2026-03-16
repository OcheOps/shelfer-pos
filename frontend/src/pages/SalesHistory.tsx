import { useState, useEffect } from 'react';
import { GetRecentSales, GetSaleItems } from '../../wailsjs/go/main/App';

interface Sale {
  id: string; external_ref: string; total_amount: number;
  payment_method: string; status: string; sold_at: string;
}

interface SaleItem {
  product_name: string; quantity: number; unit_price: number; line_total: number;
}

function fmt(n: number) { return '₦' + n.toLocaleString('en-NG'); }

export default function SalesHistory() {
  const [sales, setSales] = useState<Sale[]>([]);
  const [selected, setSelected] = useState<Sale | null>(null);
  const [items, setItems] = useState<SaleItem[]>([]);

  useEffect(() => {
    GetRecentSales().then(setSales);
  }, []);

  const viewItems = async (sale: Sale) => {
    setSelected(sale);
    const result = await GetSaleItems(sale.id);
    setItems(result || []);
  };

  return (
    <div>
      <div className="page-header"><h1>Sales History</h1><p>Recent transactions from this device</p></div>
      <table>
        <thead><tr><th>Reference</th><th>Amount</th><th>Payment</th><th>Time</th><th></th></tr></thead>
        <tbody>
          {sales.map(s => (
            <tr key={s.id}>
              <td style={{ fontFamily: 'monospace' }}>{s.external_ref}</td>
              <td style={{ fontWeight: 600 }}>{fmt(s.total_amount)}</td>
              <td><span className="badge badge-gray" style={{ textTransform: 'capitalize' }}>{s.payment_method}</span></td>
              <td>{new Date(s.sold_at).toLocaleString()}</td>
              <td><button className="btn-outline" onClick={() => viewItems(s)}>View</button></td>
            </tr>
          ))}
          {sales.length === 0 && <tr><td colSpan={5} style={{ textAlign: 'center', padding: 40, color: '#9ca3af' }}>No sales yet</td></tr>}
        </tbody>
      </table>

      {selected && (
        <div className="success-overlay" onClick={() => setSelected(null)}>
          <div className="success-card" onClick={e => e.stopPropagation()} style={{ textAlign: 'left', width: 400 }}>
            <h2>{selected.external_ref}</h2>
            <p style={{ marginBottom: 12 }}>{fmt(selected.total_amount)} — {selected.payment_method}</p>
            <table>
              <thead><tr><th>Product</th><th>Qty</th><th>Price</th><th>Total</th></tr></thead>
              <tbody>
                {items.map((item, i) => (
                  <tr key={i}><td>{item.product_name}</td><td>{item.quantity}</td><td>{fmt(item.unit_price)}</td><td>{fmt(item.line_total)}</td></tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}

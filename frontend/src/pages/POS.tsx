import { useState, useRef, useEffect } from 'react';
import { SearchProducts, GetProductByBarcode, CompleteSale, FormatReceiptText } from '../../wailsjs/go/main/App';

interface Product {
  id: string; sku: string; barcode: string; name: string;
  category: string; base_price: number;
}

interface CartEntry { product: Product; quantity: number; }

function fmt(n: number) { return '₦' + n.toLocaleString('en-NG', { minimumFractionDigits: 0 }); }

export default function POS() {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<Product[]>([]);
  const [cart, setCart] = useState<CartEntry[]>([]);
  const [payMethod, setPayMethod] = useState('cash');
  const [showSuccess, setShowSuccess] = useState(false);
  const [lastSaleId, setLastSaleId] = useState('');
  const [lastTotal, setLastTotal] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => { inputRef.current?.focus(); }, []);

  const handleSearch = async (val: string) => {
    setQuery(val);
    if (val.length < 2) { setResults([]); return; }
    const byBarcode = await GetProductByBarcode(val);
    if (byBarcode?.id) { addToCart(byBarcode as Product); setQuery(''); setResults([]); return; }
    const products = await SearchProducts(val);
    setResults(products || []);
  };

  const addToCart = (product: Product) => {
    setCart(prev => {
      const existing = prev.find(e => e.product.id === product.id);
      if (existing) return prev.map(e => e.product.id === product.id ? { ...e, quantity: e.quantity + 1 } : e);
      return [...prev, { product, quantity: 1 }];
    });
  };

  const updateQty = (id: string, delta: number) => {
    setCart(prev => prev.map(e => e.product.id === id ? { ...e, quantity: Math.max(1, e.quantity + delta) } : e));
  };

  const removeItem = (id: string) => setCart(prev => prev.filter(e => e.product.id !== id));

  const total = cart.reduce((sum, e) => sum + e.product.base_price * e.quantity, 0);

  const handleCheckout = async () => {
    if (cart.length === 0) return;
    try {
      const sale = await CompleteSale({
        items: cart.map(e => ({ product_id: e.product.id, product_name: e.product.name, quantity: e.quantity, unit_price: e.product.base_price })),
        payment_method: payMethod,
      } as any);
      setLastTotal(total);
      setLastSaleId(sale.id);
      setShowSuccess(true);
      setCart([]);
      setQuery('');
      setResults([]);
    } catch (err) {
      alert('Sale failed: ' + err);
    }
  };

  const handlePrint = async () => {
    if (!lastSaleId) return;
    const text = await FormatReceiptText(lastSaleId);
    if (text) {
      const win = window.open('', '_blank', 'width=400,height=600');
      if (win) {
        win.document.write(`<pre style="font-family:monospace;font-size:12px;white-space:pre-wrap">${text}</pre>`);
        win.document.close();
        win.print();
      }
    }
  };

  const dismissSuccess = () => { setShowSuccess(false); inputRef.current?.focus(); };

  return (
    <div className="pos-layout">
      <div className="pos-search">
        <input ref={inputRef} className="search-input" placeholder="Search product or scan barcode..."
          value={query} onChange={e => handleSearch(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter' && results.length === 1) { addToCart(results[0]); setQuery(''); setResults([]); } }} />
        <div className="product-grid">
          {results.map(p => (
            <div key={p.id} className="product-card" onClick={() => { addToCart(p); setQuery(''); setResults([]); inputRef.current?.focus(); }}>
              <div className="name">{p.name}</div>
              <div className="price">{fmt(p.base_price)}</div>
              <div className="sku">{p.sku}</div>
            </div>
          ))}
          {query.length >= 2 && results.length === 0 && <div style={{ padding: 20, color: '#9ca3af' }}>No products found</div>}
        </div>
      </div>

      <div className="pos-cart">
        <div className="cart-header">Cart ({cart.length} items)</div>
        <div className="cart-items">
          {cart.map(e => (
            <div key={e.product.id} className="cart-item">
              <span className="item-name">{e.product.name}</span>
              <button className="qty-btn" onClick={() => updateQty(e.product.id, -1)}>-</button>
              <span className="item-qty">{e.quantity}</span>
              <button className="qty-btn" onClick={() => updateQty(e.product.id, 1)}>+</button>
              <span className="item-total">{fmt(e.product.base_price * e.quantity)}</span>
              <span className="item-remove" onClick={() => removeItem(e.product.id)}>×</span>
            </div>
          ))}
          {cart.length === 0 && <div style={{ textAlign: 'center', padding: 40, color: '#9ca3af' }}>Cart is empty</div>}
        </div>
        <div className="cart-total"><span>Total</span><span>{fmt(total)}</span></div>
        <div className="payment-row">
          {['cash', 'card', 'mobile'].map(m => (
            <button key={m} className={`pay-btn ${payMethod === m ? 'active' : ''}`} onClick={() => setPayMethod(m)}>{m.charAt(0).toUpperCase() + m.slice(1)}</button>
          ))}
        </div>
        <button className="checkout-btn" disabled={cart.length === 0} onClick={handleCheckout}>Complete Sale — {fmt(total)}</button>
        <button className="clear-btn" onClick={() => setCart([])}>Clear Cart</button>
      </div>

      {showSuccess && (
        <div className="success-overlay" onClick={dismissSuccess}>
          <div className="success-card" onClick={e => e.stopPropagation()}>
            <div className="check">✅</div>
            <h2>Sale Complete</h2>
            <p>{fmt(lastTotal)} — {payMethod}</p>
            <div style={{ marginTop: 16, display: 'flex', gap: 8, justifyContent: 'center' }}>
              <button className="btn-outline" onClick={handlePrint}>🖨 Print Receipt</button>
              <button className="btn-primary" style={{ width: 'auto', padding: '8px 24px' }} onClick={dismissSuccess}>Done</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

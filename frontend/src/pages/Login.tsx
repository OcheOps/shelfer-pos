import { useState, useEffect } from 'react';
import { Login as DoLogin } from '../../wailsjs/go/main/App';

interface Props { onSuccess: () => void; }

export default function Login({ onSuccess }: Props) {
  const [url, setUrl] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [showUrl, setShowUrl] = useState(false);

  // Load saved URL or default
  useEffect(() => {
    const saved = localStorage.getItem('shelfer_backend_url');
    setUrl(saved || 'http://192.168.1.20:8080');
  }, []);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      localStorage.setItem('shelfer_backend_url', url);
      await DoLogin(url, email, password);
      onSuccess();
    } catch (err: any) {
      setError(typeof err === 'string' ? err : err.message || 'Login failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="login-page">
      <div className="login-card">
        <h1>Shelfer POS</h1>
        <p>Sign in to start selling</p>
        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Email</label>
            <input type="email" value={email} onChange={e => setEmail(e.target.value)} required autoFocus />
          </div>
          <div className="form-group">
            <label>Password</label>
            <input type="password" value={password} onChange={e => setPassword(e.target.value)} required />
          </div>
          {error && <div className="error-msg">{error}</div>}
          <button type="submit" className="btn-primary" disabled={loading}>
            {loading ? 'Connecting...' : 'Sign In'}
          </button>
        </form>
        <div style={{ marginTop: 16, textAlign: 'center' }}>
          <button onClick={() => setShowUrl(!showUrl)}
            style={{ background: 'none', border: 'none', color: '#9ca3af', fontSize: 12, cursor: 'pointer' }}>
            {showUrl ? 'Hide server settings' : 'Server settings'}
          </button>
          {showUrl && (
            <div className="form-group" style={{ marginTop: 8 }}>
              <label style={{ fontSize: 12 }}>Server URL</label>
              <input value={url} onChange={e => setUrl(e.target.value)} style={{ fontSize: 13 }} />
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

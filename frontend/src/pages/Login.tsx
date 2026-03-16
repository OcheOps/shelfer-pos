import { useState } from 'react';
import { Login as DoLogin } from '../../wailsjs/go/main/App';

interface Props { onSuccess: () => void; }

export default function Login({ onSuccess }: Props) {
  const [url, setUrl] = useState('http://localhost:8080');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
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
            <label>Backend URL</label>
            <input value={url} onChange={e => setUrl(e.target.value)} required />
          </div>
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
      </div>
    </div>
  );
}

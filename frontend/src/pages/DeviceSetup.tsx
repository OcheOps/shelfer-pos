import { useState, useEffect } from 'react';
import { CompleteSetup, Logout } from '../../wailsjs/go/main/App';

interface Props { onComplete: () => void; onBack: () => void; }

export default function DeviceSetup({ onComplete, onBack }: Props) {
  const [status, setStatus] = useState('Setting up device...');
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);

  useEffect(() => { doSetup(); }, []);

  const doSetup = async () => {
    setError('');
    setStatus('Registering device...');
    try {
      const msg = await CompleteSetup();
      setStatus(msg);
      setDone(true);
      setTimeout(onComplete, 1500);
    } catch (err: any) {
      const msg = typeof err === 'string' ? err : err.message || 'Setup failed';
      if (msg.includes('no session or branch')) {
        setError('No branch found. Please add a branch in the web dashboard first.');
      } else if (msg.includes('register device')) {
        setError('Device registration failed. Check your network and try again.');
      } else if (msg.includes('catalog')) {
        setError('Could not download products. Check network and try again.');
      } else {
        setError(msg);
      }
      setStatus('Setup failed');
    }
  };

  const handleBack = () => { Logout(); onBack(); };

  return (
    <div className="login-page">
      <div className="login-card" style={{ textAlign: 'center' }}>
        <h1>Device Setup</h1>
        <p style={{ marginBottom: 20 }}>{status}</p>
        {!done && !error && <div className="spinner" />}
        {done && <div style={{ fontSize: 48, marginBottom: 12 }}>✅</div>}
        {error && (
          <>
            <div className="error-msg">{error}</div>
            <div style={{ display: 'flex', gap: 8, marginTop: 12, justifyContent: 'center' }}>
              <button className="btn-primary" onClick={doSetup}>Retry</button>
              <button className="clear-btn" onClick={handleBack}>← Back to Login</button>
            </div>
          </>
        )}
      </div>
    </div>
  );
}

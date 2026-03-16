import { useState, useEffect } from 'react';
import { CompleteSetup } from '../../wailsjs/go/main/App';

interface Props { onComplete: () => void; }

export default function DeviceSetup({ onComplete }: Props) {
  const [status, setStatus] = useState('Setting up device...');
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);

  useEffect(() => {
    doSetup();
  }, []);

  const doSetup = async () => {
    setError('');
    setStatus('Registering device...');
    try {
      const msg = await CompleteSetup();
      setStatus(msg);
      setDone(true);
      setTimeout(onComplete, 1500);
    } catch (err: any) {
      setError(typeof err === 'string' ? err : err.message || 'Setup failed');
      setStatus('Setup failed');
    }
  };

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
            <button className="btn-primary" style={{ marginTop: 12 }} onClick={doSetup}>Retry</button>
          </>
        )}
      </div>
    </div>
  );
}

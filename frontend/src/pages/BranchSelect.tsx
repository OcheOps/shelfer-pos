import { useState, useEffect } from 'react';
import { GetBranches, SelectBranch, Logout } from '../../wailsjs/go/main/App';

interface Branch { id: string; name: string; code: string; }
interface Props { onComplete: () => void; onBack: () => void; }

export default function BranchSelect({ onComplete, onBack }: Props) {
  const [branches, setBranches] = useState<Branch[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    GetBranches().then(b => { setBranches(b || []); setLoading(false); }).catch(() => setLoading(false));
  }, []);

  const select = async (b: Branch) => {
    setError('');
    try {
      await SelectBranch(b.id, b.name);
      onComplete();
    } catch (err: any) {
      setError(typeof err === 'string' ? err : 'Failed to select branch');
    }
  };

  return (
    <div className="login-page">
      <div className="login-card" style={{ width: 440 }}>
        <h1>Select Branch</h1>
        <p>Choose the branch this device operates from</p>
        {loading ? <div style={{ padding: 20, textAlign: 'center', color: '#6b7280' }}>Loading branches...</div> :
          branches.length === 0 ? <div style={{ padding: 20, textAlign: 'center', color: '#6b7280' }}>No branches found</div> :
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {branches.map(b => (
              <button key={b.id} className="branch-option" onClick={() => select(b)}>
                <div style={{ fontWeight: 600 }}>{b.name}</div>
                <div style={{ fontSize: 12, color: '#6b7280' }}>{b.code}</div>
              </button>
            ))}
          </div>
        }
        {error && <div className="error-msg" style={{ marginTop: 12 }}>{error}</div>}
        {branches.length === 0 && !loading && (
          <div style={{ marginTop: 12, textAlign: 'center', color: '#6b7280', fontSize: 13 }}>
            Add a branch in the web dashboard first.
          </div>
        )}
        <button className="clear-btn" style={{ marginTop: 16 }} onClick={() => { Logout(); onBack(); }}>← Back to Login</button>
      </div>
    </div>
  );
}

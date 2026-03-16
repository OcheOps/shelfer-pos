import { useState, useEffect } from 'react';
import { GetSyncStatus, GetRecentSyncEvents, RetrySync } from '../../wailsjs/go/main/App';

interface SyncStatusData {
  pending_count: number; failed_count: number; synced_count: number;
  last_sync_time: string; last_heartbeat: string;
}

interface SyncEvent {
  id: string; event_id: string; event_type: string; status: string;
  error_message: string; created_at: string; synced_at?: string;
}

export default function SyncStatus() {
  const [status, setStatus] = useState<SyncStatusData | null>(null);
  const [events, setEvents] = useState<SyncEvent[]>([]);

  const refresh = () => {
    GetSyncStatus().then(setStatus);
    GetRecentSyncEvents().then(setEvents);
  };

  useEffect(() => { refresh(); const t = setInterval(refresh, 10000); return () => clearInterval(t); }, []);

  const badgeClass = (s: string) => {
    if (s === 'synced') return 'badge badge-green';
    if (s === 'pending') return 'badge badge-yellow';
    if (s === 'failed') return 'badge badge-red';
    return 'badge badge-gray';
  };

  return (
    <div>
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div><h1>Sync Status</h1><p>Cloud synchronization status</p></div>
        <button className="btn-outline" onClick={() => { RetrySync(); setTimeout(refresh, 2000); }}>Retry Sync</button>
      </div>

      {status && (
        <div className="stats-grid">
          <div className="stat-card"><div className="stat-label">Pending</div><div className="stat-value" style={{ color: '#d97706' }}>{status.pending_count}</div></div>
          <div className="stat-card"><div className="stat-label">Failed</div><div className="stat-value" style={{ color: '#dc2626' }}>{status.failed_count}</div></div>
          <div className="stat-card"><div className="stat-label">Synced</div><div className="stat-value" style={{ color: '#059669' }}>{status.synced_count}</div></div>
          <div className="stat-card"><div className="stat-label">Last Sync</div><div className="stat-value" style={{ fontSize: 14 }}>{status.last_sync_time || 'Never'}</div></div>
        </div>
      )}

      <table>
        <thead><tr><th>Event</th><th>Type</th><th>Status</th><th>Error</th><th>Created</th></tr></thead>
        <tbody>
          {events.map(e => (
            <tr key={e.id}>
              <td style={{ fontFamily: 'monospace', fontSize: 11 }}>{e.event_id.slice(0, 16)}</td>
              <td>{e.event_type}</td>
              <td><span className={badgeClass(e.status)}>{e.status}</span></td>
              <td style={{ maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', color: '#dc2626', fontSize: 12 }}>{e.error_message}</td>
              <td>{new Date(e.created_at).toLocaleString()}</td>
            </tr>
          ))}
          {events.length === 0 && <tr><td colSpan={5} style={{ textAlign: 'center', padding: 40, color: '#9ca3af' }}>No sync events</td></tr>}
        </tbody>
      </table>
    </div>
  );
}

import { useState, useEffect } from 'react';
import { GetSyncStatus, GetRecentSyncEvents, RetrySync, RetrySingleEvent, RetryAllFailed } from '../../wailsjs/go/main/App';

interface SyncStatusData { pending_count: number; failed_count: number; synced_count: number; last_sync_time: string; last_heartbeat: string; queue_size: number; }
interface SyncEvent { id: string; event_id: string; event_type: string; status: string; error_message: string; created_at: string; synced_at?: string; }

export default function SyncStatus() {
  const [status, setStatus] = useState<SyncStatusData | null>(null);
  const [events, setEvents] = useState<SyncEvent[]>([]);

  const refresh = () => { GetSyncStatus().then(setStatus); GetRecentSyncEvents().then(setEvents); };
  useEffect(() => { refresh(); const t = setInterval(refresh, 10000); return () => clearInterval(t); }, []);

  const badge = (s: string) => {
    if (s === 'synced') return 'badge badge-green';
    if (s === 'pending') return 'badge badge-yellow';
    if (s === 'failed') return 'badge badge-red';
    return 'badge badge-gray';
  };

  const handleRetryOne = async (id: string) => { await RetrySingleEvent(id); setTimeout(refresh, 2000); };
  const handleRetryAll = async () => { await RetryAllFailed(); setTimeout(refresh, 2000); };

  return (
    <div>
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div><h1>Sync Status</h1><p>Cloud synchronization</p></div>
        <div style={{ display: 'flex', gap: 8 }}>
          {status && status.failed_count > 0 && <button className="btn-outline" style={{ color: '#dc2626' }} onClick={handleRetryAll}>Retry All Failed ({status.failed_count})</button>}
          <button className="btn-outline" onClick={() => { RetrySync(); setTimeout(refresh, 2000); }}>Sync Now</button>
        </div>
      </div>

      {status && (
        <div className="stats-grid">
          <div className="stat-card"><div className="stat-label">Pending</div><div className="stat-value" style={{ color: '#d97706' }}>{status.pending_count}</div></div>
          <div className="stat-card"><div className="stat-label">Failed</div><div className="stat-value" style={{ color: '#dc2626' }}>{status.failed_count}</div></div>
          <div className="stat-card"><div className="stat-label">Synced</div><div className="stat-value" style={{ color: '#059669' }}>{status.synced_count}</div></div>
          <div className="stat-card"><div className="stat-label">Queue Size</div><div className="stat-value">{status.queue_size}</div></div>
          <div className="stat-card"><div className="stat-label">Last Sync</div><div className="stat-value" style={{ fontSize: 13 }}>{status.last_sync_time ? new Date(status.last_sync_time).toLocaleString() : 'Never'}</div></div>
          <div className="stat-card"><div className="stat-label">Last Heartbeat</div><div className="stat-value" style={{ fontSize: 13 }}>{status.last_heartbeat ? new Date(status.last_heartbeat).toLocaleString() : 'Never'}</div></div>
        </div>
      )}

      <table>
        <thead><tr><th>Event</th><th>Type</th><th>Status</th><th>Error</th><th>Created</th><th></th></tr></thead>
        <tbody>
          {events.map(e => (
            <tr key={e.id}>
              <td style={{ fontFamily: 'monospace', fontSize: 11 }}>{e.event_id.slice(0, 20)}</td>
              <td>{e.event_type}</td>
              <td><span className={badge(e.status)}>{e.status}</span></td>
              <td style={{ maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', color: '#dc2626', fontSize: 12 }}>{e.error_message}</td>
              <td style={{ fontSize: 12 }}>{new Date(e.created_at).toLocaleString()}</td>
              <td>{e.status === 'failed' && <button className="btn-outline" style={{ fontSize: 11, padding: '4px 8px' }} onClick={() => handleRetryOne(e.id)}>Retry</button>}</td>
            </tr>
          ))}
          {events.length === 0 && <tr><td colSpan={6} style={{ textAlign: 'center', padding: 40, color: '#9ca3af' }}>No sync events</td></tr>}
        </tbody>
      </table>
    </div>
  );
}

package repository

import (
	"database/sql"
	"fmt"

	"shelfer-pos/internal/domain"
)

type SyncRepo struct {
	db *sql.DB
}

func NewSyncRepo(db *sql.DB) *SyncRepo {
	return &SyncRepo{db: db}
}

func (r *SyncRepo) Create(evt *domain.SyncEvent) error {
	_, err := r.db.Exec(
		`INSERT INTO sync_events (id, event_id, event_type, payload_json, status, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		evt.ID, evt.EventID, evt.EventType, evt.PayloadJSON, evt.Status, evt.CreatedAt,
	)
	return err
}

func (r *SyncRepo) GetPending(limit int) ([]domain.SyncEvent, error) {
	return r.queryEvents(
		`SELECT id, event_id, event_type, payload_json, status, error_message, created_at, synced_at
		 FROM sync_events WHERE status IN ('pending', 'failed') ORDER BY created_at ASC LIMIT ?`, limit,
	)
}

func (r *SyncRepo) MarkSynced(id string) error {
	_, err := r.db.Exec(`UPDATE sync_events SET status = 'synced', synced_at = datetime('now'), error_message = '' WHERE id = ?`, id)
	return err
}

func (r *SyncRepo) MarkFailed(id, errMsg string) error {
	_, err := r.db.Exec(`UPDATE sync_events SET status = 'failed', error_message = ? WHERE id = ?`, errMsg, id)
	return err
}

// ResetToRetry marks a single failed event as pending for retry.
func (r *SyncRepo) ResetToRetry(id string) error {
	_, err := r.db.Exec(`UPDATE sync_events SET status = 'pending', error_message = '' WHERE id = ? AND status = 'failed'`, id)
	return err
}

// ResetAllFailed marks all failed events as pending.
func (r *SyncRepo) ResetAllFailed() (int, error) {
	result, err := r.db.Exec(`UPDATE sync_events SET status = 'pending', error_message = '' WHERE status = 'failed'`)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

// GetSyncStatusForSale returns the sync status for a specific sale event.
func (r *SyncRepo) GetSyncStatusForSale(saleID string) string {
	eventID := "pos-" + saleID
	var status string
	r.db.QueryRow(`SELECT status FROM sync_events WHERE event_id = ?`, eventID).Scan(&status)
	if status == "" {
		return "unknown"
	}
	return status
}

func (r *SyncRepo) GetStatus() domain.SyncStatus {
	var s domain.SyncStatus
	r.db.QueryRow(`SELECT COUNT(*) FROM sync_events WHERE status = 'pending'`).Scan(&s.PendingCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM sync_events WHERE status = 'failed'`).Scan(&s.FailedCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM sync_events WHERE status = 'synced'`).Scan(&s.SyncedCount)
	r.db.QueryRow(`SELECT COALESCE(MAX(synced_at), '') FROM sync_events WHERE status = 'synced'`).Scan(&s.LastSyncTime)
	r.db.QueryRow(`SELECT COALESCE(MAX(created_at), '') FROM sync_events WHERE event_type = 'device.heartbeat'`).Scan(&s.LastHeartbeat)
	r.db.QueryRow(`SELECT COUNT(*) FROM sync_events`).Scan(&s.QueueSize)
	return s
}

func (r *SyncRepo) ListRecent(limit int) ([]domain.SyncEvent, error) {
	return r.queryEvents(
		`SELECT id, event_id, event_type, payload_json, status, error_message, created_at, synced_at
		 FROM sync_events ORDER BY created_at DESC LIMIT ?`, limit,
	)
}

// CleanupOldSynced removes synced events older than the given number of days.
func (r *SyncRepo) CleanupOldSynced(olderThanDays int) (int, error) {
	result, err := r.db.Exec(
		`DELETE FROM sync_events WHERE status = 'synced' AND synced_at < datetime('now', ? || ' days')`,
		fmt.Sprintf("-%d", olderThanDays),
	)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

func (r *SyncRepo) queryEvents(query string, args ...any) ([]domain.SyncEvent, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.SyncEvent
	for rows.Next() {
		var e domain.SyncEvent
		if err := rows.Scan(&e.ID, &e.EventID, &e.EventType, &e.PayloadJSON, &e.Status, &e.ErrorMessage, &e.CreatedAt, &e.SyncedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

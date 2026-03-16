package repository

import (
	"database/sql"

	"shelfer-pos/internal/domain"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (r *SessionRepo) Save(s *domain.Session) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO auth_session (id, user_id, user_name, user_role, tenant_id, tenant_name, branch_id, branch_name, device_id, device_code, access_token, refresh_token, updated_at)
		 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		s.UserID, s.UserName, s.UserRole, s.TenantID, s.TenantName, s.BranchID, s.BranchName, s.DeviceID, s.DeviceCode, s.AccessToken, s.RefreshToken,
	)
	return err
}

func (r *SessionRepo) Get() (*domain.Session, error) {
	var s domain.Session
	err := r.db.QueryRow(
		`SELECT user_id, user_name, user_role, tenant_id, tenant_name, branch_id, branch_name, device_id, device_code, access_token, refresh_token FROM auth_session WHERE id = 1`,
	).Scan(&s.UserID, &s.UserName, &s.UserRole, &s.TenantID, &s.TenantName, &s.BranchID, &s.BranchName, &s.DeviceID, &s.DeviceCode, &s.AccessToken, &s.RefreshToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepo) Clear() error {
	_, err := r.db.Exec(`DELETE FROM auth_session`)
	return err
}

func (r *SessionRepo) GetConfig(key string) string {
	var val string
	r.db.QueryRow(`SELECT value FROM app_config WHERE key = ?`, key).Scan(&val)
	return val
}

func (r *SessionRepo) SetConfig(key, value string) error {
	_, err := r.db.Exec(`INSERT OR REPLACE INTO app_config (key, value) VALUES (?, ?)`, key, value)
	return err
}

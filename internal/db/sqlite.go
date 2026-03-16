package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

func Open() (*sql.DB, error) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".shelfer-pos")
	os.MkdirAll(dir, 0755)
	dbPath := filepath.Join(dir, "shelfer.db")

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS app_config (key TEXT PRIMARY KEY, value TEXT NOT NULL);

	CREATE TABLE IF NOT EXISTS auth_session (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		user_id TEXT NOT NULL, user_name TEXT NOT NULL, user_role TEXT NOT NULL,
		tenant_id TEXT NOT NULL, tenant_name TEXT NOT NULL,
		branch_id TEXT NOT NULL, branch_name TEXT NOT NULL,
		device_id TEXT NOT NULL, device_code TEXT NOT NULL,
		access_token TEXT NOT NULL, refresh_token TEXT NOT NULL, updated_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY, sku TEXT NOT NULL, barcode TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL, category TEXT NOT NULL DEFAULT '',
		base_price REAL NOT NULL DEFAULT 0, cost_price REAL NOT NULL DEFAULT 0,
		reorder_level INTEGER NOT NULL DEFAULT 0, is_active INTEGER NOT NULL DEFAULT 1,
		updated_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_products_barcode ON products(barcode);
	CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);

	CREATE TABLE IF NOT EXISTS stock_levels (
		product_id TEXT PRIMARY KEY, quantity_on_hand INTEGER NOT NULL DEFAULT 0, updated_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sales (
		id TEXT PRIMARY KEY, external_ref TEXT NOT NULL, cashier_id TEXT NOT NULL,
		total_amount REAL NOT NULL, payment_method TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'completed', sold_at TEXT NOT NULL, created_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sale_items (
		id TEXT PRIMARY KEY, sale_id TEXT NOT NULL, product_id TEXT NOT NULL,
		product_name TEXT NOT NULL, quantity INTEGER NOT NULL,
		unit_price REAL NOT NULL, line_total REAL NOT NULL,
		FOREIGN KEY (sale_id) REFERENCES sales(id)
	);
	CREATE INDEX IF NOT EXISTS idx_sale_items_sale ON sale_items(sale_id);

	CREATE TABLE IF NOT EXISTS sync_events (
		id TEXT PRIMARY KEY, event_id TEXT NOT NULL UNIQUE, event_type TEXT NOT NULL,
		payload_json TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending',
		error_message TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, synced_at TEXT
	);
	CREATE INDEX IF NOT EXISTS idx_sync_status ON sync_events(status);

	CREATE TABLE IF NOT EXISTS shifts (
		id TEXT PRIMARY KEY, cashier_id TEXT NOT NULL, cashier_name TEXT NOT NULL,
		opened_at TEXT NOT NULL, closed_at TEXT,
		opening_cash REAL NOT NULL DEFAULT 0, closing_cash REAL NOT NULL DEFAULT 0,
		total_sales REAL NOT NULL DEFAULT 0, sale_count INTEGER NOT NULL DEFAULT 0,
		cash_difference REAL NOT NULL DEFAULT 0, notes TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'open'
	);
	`
	_, err := db.Exec(schema)
	return err
}

package repository

import (
	"database/sql"

	"shelfer-pos/internal/domain"
)

type ProductRepo struct {
	db *sql.DB
}

func NewProductRepo(db *sql.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

func (r *ProductRepo) UpsertMany(products []domain.Product) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO products (id, sku, barcode, name, category, base_price, cost_price, reorder_level, is_active, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'))`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range products {
		active := 0
		if p.IsActive {
			active = 1
		}
		_, err := stmt.Exec(p.ID, p.SKU, p.Barcode, p.Name, p.Category, p.BasePrice, p.CostPrice, p.ReorderLevel, active)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ProductRepo) Search(query string) ([]domain.Product, error) {
	rows, err := r.db.Query(
		`SELECT id, sku, barcode, name, category, base_price, cost_price, reorder_level, is_active
		 FROM products WHERE is_active = 1 AND (name LIKE ? OR sku LIKE ? OR barcode = ?) ORDER BY name LIMIT 50`,
		"%"+query+"%", "%"+query+"%", query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.Product
	for rows.Next() {
		var p domain.Product
		var active int
		if err := rows.Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Category, &p.BasePrice, &p.CostPrice, &p.ReorderLevel, &active); err != nil {
			return nil, err
		}
		p.IsActive = active == 1
		results = append(results, p)
	}
	return results, nil
}

func (r *ProductRepo) GetByBarcode(barcode string) (*domain.Product, error) {
	var p domain.Product
	var active int
	err := r.db.QueryRow(
		`SELECT id, sku, barcode, name, category, base_price, cost_price, reorder_level, is_active
		 FROM products WHERE barcode = ? AND is_active = 1`, barcode,
	).Scan(&p.ID, &p.SKU, &p.Barcode, &p.Name, &p.Category, &p.BasePrice, &p.CostPrice, &p.ReorderLevel, &active)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	p.IsActive = active == 1
	return &p, nil
}

func (r *ProductRepo) Count() int {
	var count int
	r.db.QueryRow(`SELECT COUNT(*) FROM products WHERE is_active = 1`).Scan(&count)
	return count
}

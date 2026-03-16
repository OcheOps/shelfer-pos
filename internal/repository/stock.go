package repository

import (
	"database/sql"

	"shelfer-pos/internal/domain"
)

type StockRepo struct {
	db *sql.DB
}

func NewStockRepo(db *sql.DB) *StockRepo {
	return &StockRepo{db: db}
}

func (r *StockRepo) SetStock(productID string, qty int) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO stock_levels (product_id, quantity_on_hand, updated_at) VALUES (?, ?, datetime('now'))`,
		productID, qty,
	)
	return err
}

func (r *StockRepo) DeductStock(productID string, qty int) error {
	_, err := r.db.Exec(
		`UPDATE stock_levels SET quantity_on_hand = MAX(0, quantity_on_hand - ?), updated_at = datetime('now') WHERE product_id = ?`,
		qty, productID,
	)
	return err
}

func (r *StockRepo) GetQuantity(productID string) int {
	var qty int
	r.db.QueryRow(`SELECT quantity_on_hand FROM stock_levels WHERE product_id = ?`, productID).Scan(&qty)
	return qty
}

// CheckStock returns whether the requested quantity is available.
func (r *StockRepo) CheckStock(productID string, needed int) (available int, sufficient bool) {
	available = r.GetQuantity(productID)
	return available, available >= needed
}

// GetLowStock returns products with quantity below their reorder level.
func (r *StockRepo) GetLowStock(limit int) ([]domain.LowStockItem, error) {
	rows, err := r.db.Query(
		`SELECT p.id, p.name, p.sku, p.reorder_level, COALESCE(s.quantity_on_hand, 0)
		 FROM products p
		 LEFT JOIN stock_levels s ON s.product_id = p.id
		 WHERE p.is_active = 1 AND COALESCE(s.quantity_on_hand, 0) <= p.reorder_level AND p.reorder_level > 0
		 ORDER BY COALESCE(s.quantity_on_hand, 0) ASC
		 LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.LowStockItem
	for rows.Next() {
		var i domain.LowStockItem
		if err := rows.Scan(&i.ProductID, &i.ProductName, &i.SKU, &i.ReorderLevel, &i.QuantityOnHand); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

// SearchStock returns products with their stock quantities.
func (r *StockRepo) SearchStock(query string, limit int) ([]domain.StockSearchResult, error) {
	rows, err := r.db.Query(
		`SELECT p.id, p.name, p.sku, p.barcode, p.base_price, p.reorder_level, COALESCE(s.quantity_on_hand, 0)
		 FROM products p
		 LEFT JOIN stock_levels s ON s.product_id = p.id
		 WHERE p.is_active = 1 AND (p.name LIKE ? OR p.sku LIKE ? OR p.barcode = ?)
		 ORDER BY p.name LIMIT ?`,
		"%"+query+"%", "%"+query+"%", query, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.StockSearchResult
	for rows.Next() {
		var r domain.StockSearchResult
		if err := rows.Scan(&r.ProductID, &r.Name, &r.SKU, &r.Barcode, &r.Price, &r.ReorderLevel, &r.QuantityOnHand); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

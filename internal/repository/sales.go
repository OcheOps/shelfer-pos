package repository

import (
	"database/sql"
	"fmt"

	"shelfer-pos/internal/domain"
)

type SaleRepo struct {
	db *sql.DB
}

func NewSaleRepo(db *sql.DB) *SaleRepo {
	return &SaleRepo{db: db}
}

func (r *SaleRepo) Create(sale *domain.Sale) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO sales (id, external_ref, cashier_id, total_amount, payment_method, status, sold_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sale.ID, sale.ExternalRef, sale.CashierID, sale.TotalAmount, sale.PaymentMethod, sale.Status, sale.SoldAt, sale.CreatedAt,
	)
	if err != nil {
		return err
	}

	for _, item := range sale.Items {
		_, err = tx.Exec(
			`INSERT INTO sale_items (id, sale_id, product_id, product_name, quantity, unit_price, line_total) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			item.ID, item.SaleID, item.ProductID, item.ProductName, item.Quantity, item.UnitPrice, item.LineTotal,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *SaleRepo) ListRecent(limit int) ([]domain.Sale, error) {
	rows, err := r.db.Query(
		`SELECT s.id, s.external_ref, s.cashier_id, s.total_amount, s.payment_method, s.status, s.sold_at, s.created_at
		 FROM sales s ORDER BY s.sold_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sales []domain.Sale
	for rows.Next() {
		var s domain.Sale
		if err := rows.Scan(&s.ID, &s.ExternalRef, &s.CashierID, &s.TotalAmount, &s.PaymentMethod, &s.Status, &s.SoldAt, &s.CreatedAt); err != nil {
			return nil, err
		}
		sales = append(sales, s)
	}
	return sales, nil
}

func (r *SaleRepo) VoidSale(saleID string) error {
	_, err := r.db.Exec(`UPDATE sales SET status = 'voided' WHERE id = ? AND status = 'completed'`, saleID)
	return err
}

func (r *SaleRepo) GetDailySummary(days int) ([]domain.DailySummaryLocal, error) {
	rows, err := r.db.Query(
		`SELECT DATE(sold_at) as d,
			COUNT(*) as cnt,
			SUM(total_amount) as rev,
			SUM(CASE WHEN payment_method = 'cash' THEN total_amount ELSE 0 END),
			SUM(CASE WHEN payment_method = 'card' THEN total_amount ELSE 0 END),
			SUM(CASE WHEN payment_method = 'mobile' THEN total_amount ELSE 0 END)
		 FROM sales WHERE status = 'completed' AND sold_at >= datetime('now', ? || ' days')
		 GROUP BY d ORDER BY d DESC`,
		fmt.Sprintf("-%d", days),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.DailySummaryLocal
	for rows.Next() {
		var s domain.DailySummaryLocal
		rows.Scan(&s.Date, &s.TotalSales, &s.TotalRevenue, &s.CashSales, &s.CardSales, &s.MobileSales)
		results = append(results, s)
	}
	return results, nil
}

func (r *SaleRepo) GetItems(saleID string) ([]domain.SaleItem, error) {
	rows, err := r.db.Query(
		`SELECT id, sale_id, product_id, product_name, quantity, unit_price, line_total FROM sale_items WHERE sale_id = ?`, saleID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.SaleItem
	for rows.Next() {
		var i domain.SaleItem
		if err := rows.Scan(&i.ID, &i.SaleID, &i.ProductID, &i.ProductName, &i.Quantity, &i.UnitPrice, &i.LineTotal); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

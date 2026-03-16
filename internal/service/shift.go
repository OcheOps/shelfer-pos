package service

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"shelfer-pos/internal/domain"
)

type ShiftService struct {
	db *sql.DB
}

func NewShiftService(db *sql.DB) *ShiftService {
	return &ShiftService{db: db}
}

func (s *ShiftService) OpenShift(cashierID, cashierName string, openingCash float64) (*domain.Shift, error) {
	// Check no active shift
	active := s.GetActiveShift()
	if active != nil {
		return nil, fmt.Errorf("shift already open since %s", active.OpenedAt)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	shift := &domain.Shift{
		ID:           uuid.New().String(),
		CashierID:    cashierID,
		CashierName:  cashierName,
		OpenedAt:     now,
		OpeningCash:  openingCash,
		Status:       "open",
	}

	_, err := s.db.Exec(
		`INSERT INTO shifts (id, cashier_id, cashier_name, opened_at, opening_cash, status)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		shift.ID, shift.CashierID, shift.CashierName, shift.OpenedAt, shift.OpeningCash, shift.Status,
	)
	if err != nil {
		return nil, err
	}
	return shift, nil
}

func (s *ShiftService) CloseShift(closingCash float64, notes string) (*domain.Shift, error) {
	active := s.GetActiveShift()
	if active == nil {
		return nil, fmt.Errorf("no active shift")
	}

	now := time.Now().UTC().Format(time.RFC3339)

	// Calculate shift totals from sales during this shift
	var totalSales float64
	var saleCount int
	s.db.QueryRow(
		`SELECT COALESCE(COUNT(*), 0), COALESCE(SUM(total_amount), 0)
		 FROM sales WHERE sold_at >= ? AND status = 'completed'`, active.OpenedAt,
	).Scan(&saleCount, &totalSales)

	active.ClosedAt = &now
	active.ClosingCash = closingCash
	active.TotalSales = totalSales
	active.SaleCount = saleCount
	active.CashDifference = closingCash - active.OpeningCash - totalSales
	active.Notes = notes
	active.Status = "closed"

	_, err := s.db.Exec(
		`UPDATE shifts SET closed_at = ?, closing_cash = ?, total_sales = ?, sale_count = ?,
		 cash_difference = ?, notes = ?, status = 'closed'
		 WHERE id = ?`,
		now, closingCash, totalSales, saleCount, active.CashDifference, notes, active.ID,
	)
	if err != nil {
		return nil, err
	}
	return active, nil
}

func (s *ShiftService) GetActiveShift() *domain.Shift {
	var shift domain.Shift
	err := s.db.QueryRow(
		`SELECT id, cashier_id, cashier_name, opened_at, opening_cash, status
		 FROM shifts WHERE status = 'open' ORDER BY opened_at DESC LIMIT 1`,
	).Scan(&shift.ID, &shift.CashierID, &shift.CashierName, &shift.OpenedAt, &shift.OpeningCash, &shift.Status)
	if err != nil {
		return nil
	}
	return &shift
}

func (s *ShiftService) GetRecentShifts(limit int) []domain.Shift {
	rows, err := s.db.Query(
		`SELECT id, cashier_id, cashier_name, opened_at, closed_at, opening_cash, closing_cash,
		 total_sales, sale_count, cash_difference, notes, status
		 FROM shifts ORDER BY opened_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var shifts []domain.Shift
	for rows.Next() {
		var sh domain.Shift
		rows.Scan(&sh.ID, &sh.CashierID, &sh.CashierName, &sh.OpenedAt, &sh.ClosedAt,
			&sh.OpeningCash, &sh.ClosingCash, &sh.TotalSales, &sh.SaleCount,
			&sh.CashDifference, &sh.Notes, &sh.Status)
		shifts = append(shifts, sh)
	}
	return shifts
}

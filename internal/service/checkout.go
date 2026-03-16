package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"shelfer-pos/internal/domain"
	"shelfer-pos/internal/repository"
)

type CheckoutService struct {
	sales *repository.SaleRepo
	stock *repository.StockRepo
	sync  *repository.SyncRepo
	sess  *repository.SessionRepo
}

func NewCheckoutService(sales *repository.SaleRepo, stock *repository.StockRepo, sync *repository.SyncRepo, sess *repository.SessionRepo) *CheckoutService {
	return &CheckoutService{sales: sales, stock: stock, sync: sync, sess: sess}
}

type CompleteSaleInput struct {
	Items         []CartItemInput `json:"items"`
	PaymentMethod string          `json:"payment_method"`
}

type CartItemInput struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
}

// ValidateStock checks all items have sufficient stock. Returns first insufficiency found.
func (s *CheckoutService) ValidateStock(items []CartItemInput) *domain.StockCheckResult {
	strictMode := s.sess.GetConfig("strict_stock_mode") != "false" // default: strict

	for _, ci := range items {
		available, sufficient := s.stock.CheckStock(ci.ProductID, ci.Quantity)
		if !sufficient && strictMode {
			return &domain.StockCheckResult{
				ProductID:   ci.ProductID,
				ProductName: ci.ProductName,
				Available:   available,
				Requested:   ci.Quantity,
				Sufficient:  false,
			}
		}
	}
	return nil
}

func (s *CheckoutService) CompleteSale(input CompleteSaleInput) (*domain.Sale, error) {
	session, err := s.sess.Get()
	if err != nil || session == nil {
		return nil, fmt.Errorf("no active session")
	}

	// Stock validation
	if check := s.ValidateStock(input.Items); check != nil {
		return nil, fmt.Errorf("insufficient stock for %s: %d available, %d requested",
			check.ProductName, check.Available, check.Requested)
	}

	now := time.Now().UTC()
	saleID := uuid.New().String()
	externalRef := fmt.Sprintf("POS-%s", saleID[:8])

	var total float64
	var items []domain.SaleItem
	for _, ci := range input.Items {
		lineTotal := ci.UnitPrice * float64(ci.Quantity)
		total += lineTotal
		items = append(items, domain.SaleItem{
			ID:          uuid.New().String(),
			SaleID:      saleID,
			ProductID:   ci.ProductID,
			ProductName: ci.ProductName,
			Quantity:    ci.Quantity,
			UnitPrice:   ci.UnitPrice,
			LineTotal:   lineTotal,
		})
	}

	sale := &domain.Sale{
		ID:            saleID,
		ExternalRef:   externalRef,
		CashierID:     session.UserID,
		TotalAmount:   total,
		PaymentMethod: input.PaymentMethod,
		Status:        "completed",
		SoldAt:        now.Format(time.RFC3339),
		CreatedAt:     now.Format(time.RFC3339),
		Items:         items,
	}

	if err := s.sales.Create(sale); err != nil {
		return nil, fmt.Errorf("save sale: %w", err)
	}

	for _, ci := range input.Items {
		s.stock.DeductStock(ci.ProductID, ci.Quantity)
	}

	// Create sync event
	syncPayload := map[string]any{
		"external_sale_ref": externalRef,
		"cashier_id":        session.UserID,
		"total_amount":      total,
		"payment_method":    input.PaymentMethod,
		"sold_at":           sale.SoldAt,
		"items": func() []map[string]any {
			var out []map[string]any
			for _, ci := range input.Items {
				out = append(out, map[string]any{
					"product_id": ci.ProductID,
					"quantity":   ci.Quantity,
					"unit_price": ci.UnitPrice,
					"line_total": ci.UnitPrice * float64(ci.Quantity),
				})
			}
			return out
		}(),
	}

	payloadJSON, _ := json.Marshal(syncPayload)
	eventID := fmt.Sprintf("pos-%s", saleID)

	s.sync.Create(&domain.SyncEvent{
		ID:          uuid.New().String(),
		EventID:     eventID,
		EventType:   "sale.created",
		PayloadJSON: string(payloadJSON),
		Status:      "pending",
		CreatedAt:   now.Format(time.RFC3339),
	})

	return sale, nil
}

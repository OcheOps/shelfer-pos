package service

import (
	"fmt"
	"strings"
	"time"

	"shelfer-pos/internal/domain"
)

// GenerateReceipt creates a ReceiptData from a completed sale.
func GenerateReceipt(sale *domain.Sale, session *domain.Session) *domain.ReceiptData {
	var items []domain.ReceiptItem
	for _, si := range sale.Items {
		items = append(items, domain.ReceiptItem{
			Name:  si.ProductName,
			Qty:   si.Quantity,
			Price: si.UnitPrice,
			Total: si.LineTotal,
		})
	}

	return &domain.ReceiptData{
		StoreName:     session.TenantName,
		BranchName:    session.BranchName,
		SaleRef:       sale.ExternalRef,
		CashierName:   session.UserName,
		DateTime:      time.Now().Format("02 Jan 2006 15:04"),
		Items:         items,
		Subtotal:      sale.TotalAmount,
		Total:         sale.TotalAmount,
		PaymentMethod: sale.PaymentMethod,
	}
}

// FormatReceiptText generates a plain-text receipt for printing.
func FormatReceiptText(r *domain.ReceiptData) string {
	w := 40 // receipt width in chars
	var b strings.Builder

	center := func(s string) string {
		pad := (w - len(s)) / 2
		if pad < 0 {
			pad = 0
		}
		return strings.Repeat(" ", pad) + s
	}

	line := strings.Repeat("-", w)

	b.WriteString(center(r.StoreName) + "\n")
	b.WriteString(center(r.BranchName) + "\n")
	b.WriteString(line + "\n")
	b.WriteString(fmt.Sprintf("Ref: %s\n", r.SaleRef))
	b.WriteString(fmt.Sprintf("Date: %s\n", r.DateTime))
	b.WriteString(fmt.Sprintf("Cashier: %s\n", r.CashierName))
	b.WriteString(line + "\n")

	for _, item := range r.Items {
		name := item.Name
		if len(name) > 20 {
			name = name[:20]
		}
		b.WriteString(fmt.Sprintf("%-20s %2d x %7.0f %7.0f\n", name, item.Qty, item.Price, item.Total))
	}

	b.WriteString(line + "\n")
	b.WriteString(fmt.Sprintf("%-20s %17.0f\n", "TOTAL", r.Total))
	b.WriteString(fmt.Sprintf("Payment: %s\n", strings.ToUpper(r.PaymentMethod)))
	b.WriteString(line + "\n")
	b.WriteString(center("Thank you!") + "\n")

	return b.String()
}

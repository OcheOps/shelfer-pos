package service

import (
	"fmt"
	"strings"

	"shelfer-pos/internal/domain"
)

func GenerateReceipt(sale *domain.Sale, session *domain.Session) *domain.ReceiptData {
	var items []domain.ReceiptItem
	var itemCount int
	for _, si := range sale.Items {
		items = append(items, domain.ReceiptItem{
			Name:  si.ProductName,
			Qty:   si.Quantity,
			Price: si.UnitPrice,
			Total: si.LineTotal,
		})
		itemCount += si.Quantity
	}

	return &domain.ReceiptData{
		StoreName:     session.TenantName,
		BranchName:    session.BranchName,
		SaleRef:       sale.ExternalRef,
		CashierName:   session.UserName,
		DateTime:      sale.SoldAt,
		Items:         items,
		Subtotal:      sale.TotalAmount,
		Total:         sale.TotalAmount,
		PaymentMethod: sale.PaymentMethod,
		ItemCount:     itemCount,
	}
}

// FormatReceiptText generates thermal-printer-friendly plain text receipt.
func FormatReceiptText(r *domain.ReceiptData) string {
	w := 42
	var b strings.Builder

	center := func(s string) string {
		pad := (w - len(s)) / 2
		if pad < 0 { pad = 0 }
		return strings.Repeat(" ", pad) + s
	}

	dashes := strings.Repeat("-", w)
	equals := strings.Repeat("=", w)

	b.WriteString("\n")
	b.WriteString(center(strings.ToUpper(r.StoreName)) + "\n")
	b.WriteString(center(r.BranchName) + "\n")
	b.WriteString(equals + "\n")
	b.WriteString(fmt.Sprintf("Ref:     %s\n", r.SaleRef))
	b.WriteString(fmt.Sprintf("Date:    %s\n", r.DateTime[:min(len(r.DateTime), 19)]))
	b.WriteString(fmt.Sprintf("Cashier: %s\n", r.CashierName))
	b.WriteString(dashes + "\n")
	b.WriteString(fmt.Sprintf("%-22s %4s %6s %7s\n", "Item", "Qty", "Price", "Total"))
	b.WriteString(dashes + "\n")

	for _, item := range r.Items {
		name := item.Name
		if len(name) > 22 {
			name = name[:22]
		}
		b.WriteString(fmt.Sprintf("%-22s %4d %6.0f %7.0f\n", name, item.Qty, item.Price, item.Total))
	}

	b.WriteString(dashes + "\n")
	b.WriteString(fmt.Sprintf("%-22s %4d %14.0f\n", "TOTAL", r.ItemCount, r.Total))
	b.WriteString(equals + "\n")
	b.WriteString(fmt.Sprintf("Payment: %s\n", strings.ToUpper(r.PaymentMethod)))
	b.WriteString("\n")
	b.WriteString(center("Thank you for shopping!") + "\n")
	b.WriteString(center("Please come again") + "\n")
	b.WriteString("\n")

	return b.String()
}

func min(a, b int) int {
	if a < b { return a }
	return b
}

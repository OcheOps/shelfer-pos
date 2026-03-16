package service

import (
	"bytes"
	"fmt"
	"strings"

	"shelfer-pos/internal/domain"
)

// ESC/POS command constants for thermal printers.
const (
	ESC          = 0x1B
	GS           = 0x1D
	LF           = 0x0A
	CUT          = "\x1D\x56\x00" // Full cut
	BOLD_ON      = "\x1B\x45\x01"
	BOLD_OFF     = "\x1B\x45\x00"
	ALIGN_CENTER = "\x1B\x61\x01"
	ALIGN_LEFT   = "\x1B\x61\x00"
	DOUBLE_ON    = "\x1B\x21\x30" // Double height+width
	DOUBLE_OFF   = "\x1B\x21\x00"
	INIT         = "\x1B\x40" // Initialize printer
)

// FormatESCPOS generates raw ESC/POS byte commands for a thermal printer.
func FormatESCPOS(r *domain.ReceiptData) []byte {
	var b bytes.Buffer
	w := 32 // 58mm printer ~32 chars, 80mm ~42 chars

	b.WriteString(INIT)

	// Header
	b.WriteString(ALIGN_CENTER)
	b.WriteString(DOUBLE_ON)
	b.WriteString(r.StoreName + "\n")
	b.WriteString(DOUBLE_OFF)
	b.WriteString(r.BranchName + "\n")
	b.WriteString(ALIGN_LEFT)
	b.WriteString(strings.Repeat("-", w) + "\n")

	// Info
	b.WriteString(fmt.Sprintf("Ref:     %s\n", r.SaleRef))
	dt := r.DateTime
	if len(dt) > 19 {
		dt = dt[:19]
	}
	b.WriteString(fmt.Sprintf("Date:    %s\n", dt))
	b.WriteString(fmt.Sprintf("Cashier: %s\n", r.CashierName))
	b.WriteString(strings.Repeat("-", w) + "\n")

	// Items
	for _, item := range r.Items {
		name := item.Name
		if len(name) > 18 {
			name = name[:18]
		}
		b.WriteString(fmt.Sprintf("%-18s %2dx%5.0f %5.0f\n", name, item.Qty, item.Price, item.Total))
	}

	// Total
	b.WriteString(strings.Repeat("=", w) + "\n")
	b.WriteString(BOLD_ON)
	b.WriteString(fmt.Sprintf("%-18s %12.0f\n", "TOTAL", r.Total))
	b.WriteString(BOLD_OFF)
	b.WriteString(fmt.Sprintf("Payment: %s\n", strings.ToUpper(r.PaymentMethod)))
	b.WriteString("\n")

	// Footer
	b.WriteString(ALIGN_CENTER)
	b.WriteString("Thank you!\n")
	b.WriteString("Please come again\n")
	b.WriteString("\n\n\n")
	b.WriteString(CUT)

	return b.Bytes()
}

// GetESCPOSBytes returns the raw bytes as a Go byte slice for the frontend to handle.
// The frontend can send these to a USB printer via the Wails runtime or OS command.
func GetESCPOSBytes(r *domain.ReceiptData) []byte {
	return FormatESCPOS(r)
}

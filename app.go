package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"shelfer-pos/internal/api"
	localdb "shelfer-pos/internal/db"
	"shelfer-pos/internal/domain"
	"shelfer-pos/internal/repository"
	"shelfer-pos/internal/service"
	gosync "shelfer-pos/internal/sync"
)

const appVersion = "1.1.0"

type App struct {
	ctx        context.Context
	db         *sql.DB
	sessRepo   *repository.SessionRepo
	prodRepo   *repository.ProductRepo
	stockRepo  *repository.StockRepo
	saleRepo   *repository.SaleRepo
	syncRepo   *repository.SyncRepo
	checkout   *service.CheckoutService
	shiftSvc   *service.ShiftService
	apiClient  *api.Client
	syncWorker *gosync.Worker
	lastSaleID string
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	db, err := localdb.Open()
	if err != nil { log.Fatalf("Failed to open database: %v", err) }
	a.db = db
	a.sessRepo = repository.NewSessionRepo(db)
	a.prodRepo = repository.NewProductRepo(db)
	a.stockRepo = repository.NewStockRepo(db)
	a.saleRepo = repository.NewSaleRepo(db)
	a.syncRepo = repository.NewSyncRepo(db)
	a.checkout = service.NewCheckoutService(a.saleRepo, a.stockRepo, a.syncRepo, a.sessRepo)
	a.shiftSvc = service.NewShiftService(db)
	a.apiClient = api.NewClient(a.sessRepo)
	a.syncWorker = gosync.NewWorker(a.syncRepo, a.sessRepo, a.apiClient)

	if sess, _ := a.sessRepo.Get(); sess != nil && sess.DeviceID != "" && sess.BranchID != "" {
		a.syncWorker.Start()
	}

	// Periodic sync queue cleanup (remove synced events older than 7 days)
	go func() {
		for {
			time.Sleep(1 * time.Hour)
			if n, _ := a.syncRepo.CleanupOldSynced(7); n > 0 {
				log.Printf("Cleaned up %d old sync events", n)
			}
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	if a.syncWorker != nil { a.syncWorker.Stop() }
	if a.db != nil { a.db.Close() }
}

// ======== AUTH / SETUP ========

func (a *App) GetSession() *domain.Session { s, _ := a.sessRepo.Get(); return s }

func (a *App) GetSetupState() domain.SetupState {
	sess, _ := a.sessRepo.Get()
	if sess == nil || sess.UserID == "" { return domain.SetupState{SetupMessage: "Please sign in"} }
	state := domain.SetupState{IsLoggedIn: true}
	if sess.BranchID == "" { state.NeedsBranchSelect = true; state.SetupMessage = "Select your branch"; return state }
	if a.sessRepo.GetConfig("device_registered") != "true" { state.NeedsDeviceSetup = true; state.SetupMessage = "Registering device..."; return state }
	state.IsReady = true; return state
}

func (a *App) Login(backendURL, email, password string) (*domain.Session, error) {
	a.sessRepo.SetConfig("backend_url", backendURL)

	// Login to backend
	session, err := a.apiClient.Login(backendURL, email, password)
	if err != nil { return nil, err }

	// Preserve existing device registration if same branch
	oldSess, _ := a.sessRepo.Get()
	oldDeviceID := ""
	oldDeviceCode := ""
	oldBranchID := ""
	oldRegistered := a.sessRepo.GetConfig("device_registered")
	if oldSess != nil {
		oldDeviceID = oldSess.DeviceID
		oldDeviceCode = oldSess.DeviceCode
		oldBranchID = oldSess.BranchID
	}

	// Clear user session but keep device state
	a.sessRepo.Clear()
	a.sessRepo.SetConfig("backend_url", backendURL)

	// Fetch user name
	session.UserName = a.apiClient.FetchUserName(session.AccessToken, session.UserID)
	if session.UserName == "" { session.UserName = email }

	// Fetch branches
	branches, _ := a.apiClient.FetchBranches(session.AccessToken)
	if len(branches) == 1 { session.BranchID = branches[0].ID; session.BranchName = branches[0].Name }
	session.TenantName = "Store"

	// Restore device registration if same branch (shared device, different cashier)
	if oldRegistered == "true" && oldDeviceID != "" && (session.BranchID == oldBranchID || oldBranchID != "") {
		session.DeviceID = oldDeviceID
		session.DeviceCode = oldDeviceCode
		if session.BranchID == "" { session.BranchID = oldBranchID }
		a.sessRepo.SetConfig("device_registered", "true")
		a.sessRepo.SetConfig("stock_synced", "true") // catalog already cached
	} else {
		a.sessRepo.SetConfig("device_registered", "false")
		a.sessRepo.SetConfig("stock_synced", "false")
	}

	a.sessRepo.Save(session)
	a.sessRepo.SetConfig("auth_valid", "true")
	return session, nil
}

func (a *App) GetBranches() []domain.BranchInfo {
	sess, _ := a.sessRepo.Get(); if sess == nil { return nil }
	branches, _ := a.apiClient.FetchBranches(sess.AccessToken); return branches
}

func (a *App) SelectBranch(branchID, branchName string) error {
	sess, _ := a.sessRepo.Get(); if sess == nil { return fmt.Errorf("no session") }
	sess.BranchID = branchID; sess.BranchName = branchName; return a.sessRepo.Save(sess)
}

func (a *App) RegisterDevice() error {
	sess, _ := a.sessRepo.Get()
	if sess == nil || sess.BranchID == "" { return fmt.Errorf("no session or branch") }
	if a.sessRepo.GetConfig("device_registered") == "true" && sess.DeviceID != "" { return nil }
	deviceCode := fmt.Sprintf("POS-%s", sess.UserID[:8])
	deviceID, err := a.apiClient.RegisterDevice(sess.BranchID, deviceCode, appVersion)
	if err != nil { return fmt.Errorf("register device: %w", err) }
	sess.DeviceID = deviceID; sess.DeviceCode = deviceCode
	a.sessRepo.Save(sess); a.sessRepo.SetConfig("device_registered", "true"); return nil
}

func (a *App) CompleteSetup() (string, error) {
	if err := a.RegisterDevice(); err != nil { return "", fmt.Errorf("device registration failed: %w", err) }
	products, err := a.apiClient.FetchProducts()
	if err != nil { return "", fmt.Errorf("catalog download failed: %w", err) }
	a.prodRepo.UpsertMany(products)
	sess, _ := a.sessRepo.Get()
	stock, err := a.apiClient.FetchInventory(sess.BranchID)
	if err != nil { log.Printf("Warning: inventory fetch failed: %v", err) } else {
		for _, s := range stock { a.stockRepo.SetStock(s.ProductID, s.QuantityOnHand) }
		a.sessRepo.SetConfig("stock_synced", "true")
	}
	a.syncWorker.Start()
	msg := fmt.Sprintf("Ready! %d products loaded", len(products))
	if len(stock) > 0 { msg += fmt.Sprintf(", %d stock levels synced", len(stock)) }
	return msg, nil
}

func (a *App) Logout() {
	a.syncWorker.Stop(); a.sessRepo.Clear()
	a.sessRepo.SetConfig("device_registered", "false"); a.sessRepo.SetConfig("stock_synced", "false"); a.sessRepo.SetConfig("auth_valid", "")
}

func (a *App) ResetDevice() {
	a.syncWorker.Stop(); a.sessRepo.SetConfig("device_registered", "false"); a.sessRepo.SetConfig("stock_synced", "false")
	sess, _ := a.sessRepo.Get()
	if sess != nil { sess.DeviceID = ""; sess.DeviceCode = ""; sess.BranchID = ""; sess.BranchName = ""; a.sessRepo.Save(sess) }
}

// ======== PRODUCTS ========

func (a *App) SearchProducts(query string) []domain.Product { p, _ := a.prodRepo.Search(query); if p == nil { return []domain.Product{} }; return p }
func (a *App) GetProductByBarcode(barcode string) *domain.Product { p, _ := a.prodRepo.GetByBarcode(barcode); return p }
func (a *App) GetProductCount() int { return a.prodRepo.Count() }

// ======== CHECKOUT ========

func (a *App) CompleteSale(input service.CompleteSaleInput) (*domain.Sale, error) {
	sale, err := a.checkout.CompleteSale(input)
	if err != nil { return nil, err }; a.lastSaleID = sale.ID; return sale, nil
}

func (a *App) ValidateCartStock(items []service.CartItemInput) *domain.StockCheckResult {
	return a.checkout.ValidateStock(items)
}

func (a *App) VoidSale(saleID string) error {
	if err := a.saleRepo.VoidSale(saleID); err != nil { return err }
	// Restore stock
	items, _ := a.saleRepo.GetItems(saleID)
	for _, item := range items {
		// Re-add the quantity (negative deduction = addition)
		a.db.Exec(`UPDATE stock_levels SET quantity_on_hand = quantity_on_hand + ?, updated_at = datetime('now') WHERE product_id = ?`, item.Quantity, item.ProductID)
	}
	// Create void sync event
	sess, _ := a.sessRepo.Get()
	payload, _ := json.Marshal(map[string]any{"sale_ref": saleID, "cashier_id": sess.UserID})
	a.syncRepo.Create(&domain.SyncEvent{
		ID: uuid.New().String(), EventID: fmt.Sprintf("void-%s", saleID[:8]),
		EventType: "sale.voided", PayloadJSON: string(payload),
		Status: "pending", CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	return nil
}

// ======== RECEIPTS ========

func (a *App) GetLastSaleID() string { return a.lastSaleID }

func (a *App) GenerateReceipt(saleID string) *domain.ReceiptData {
	sales, _ := a.saleRepo.ListRecent(200)
	var sale *domain.Sale
	for _, s := range sales { if s.ID == saleID { sale = &s; break } }
	if sale == nil { return nil }
	items, _ := a.saleRepo.GetItems(saleID); sale.Items = items
	sess, _ := a.sessRepo.Get()
	if sess == nil { sess = &domain.Session{TenantName: "Store", BranchName: "Branch", UserName: "Cashier"} }
	return service.GenerateReceipt(sale, sess)
}

func (a *App) FormatReceiptText(saleID string) string {
	r := a.GenerateReceipt(saleID); if r == nil { return "" }; return service.FormatReceiptText(r)
}

func (a *App) GetReceiptESCPOS(saleID string) []byte {
	r := a.GenerateReceipt(saleID); if r == nil { return nil }; return service.FormatESCPOS(r)
}

func (a *App) ReprintLastReceipt() string {
	if a.lastSaleID == "" { return "" }; return a.FormatReceiptText(a.lastSaleID)
}

// ======== SALES ========

func (a *App) GetRecentSales() []domain.Sale {
	sales, _ := a.saleRepo.ListRecent(50); if sales == nil { return []domain.Sale{} }
	for i := range sales { sales[i].SyncStatus = a.syncRepo.GetSyncStatusForSale(sales[i].ID) }; return sales
}

func (a *App) GetSaleItems(saleID string) []domain.SaleItem { items, _ := a.saleRepo.GetItems(saleID); if items == nil { return []domain.SaleItem{} }; return items }
func (a *App) GetSaleSyncStatus(saleID string) string { return a.syncRepo.GetSyncStatusForSale(saleID) }

func (a *App) GetDailySummary(days int) []domain.DailySummaryLocal {
	results, _ := a.saleRepo.GetDailySummary(days); if results == nil { return []domain.DailySummaryLocal{} }; return results
}

// ======== STOCK ========

func (a *App) GetStockQuantity(productID string) int { return a.stockRepo.GetQuantity(productID) }
func (a *App) GetLowStock() []domain.LowStockItem { i, _ := a.stockRepo.GetLowStock(50); if i == nil { return []domain.LowStockItem{} }; return i }
func (a *App) SearchStock(query string) []domain.StockSearchResult { r, _ := a.stockRepo.SearchStock(query, 50); if r == nil { return []domain.StockSearchResult{} }; return r }
func (a *App) GetStrictStockMode() bool { return a.sessRepo.GetConfig("strict_stock_mode") != "false" }
func (a *App) SetStrictStockMode(strict bool) { if strict { a.sessRepo.SetConfig("strict_stock_mode", "true") } else { a.sessRepo.SetConfig("strict_stock_mode", "false") } }

// ======== SHIFTS ========

func (a *App) OpenShift(openingCash float64) (*domain.Shift, error) {
	sess, _ := a.sessRepo.Get(); if sess == nil { return nil, fmt.Errorf("no session") }
	return a.shiftSvc.OpenShift(sess.UserID, sess.UserName, openingCash)
}

func (a *App) CloseShift(closingCash float64, notes string) (*domain.Shift, error) {
	return a.shiftSvc.CloseShift(closingCash, notes)
}

func (a *App) GetActiveShift() *domain.Shift { return a.shiftSvc.GetActiveShift() }
func (a *App) GetRecentShifts() []domain.Shift { s := a.shiftSvc.GetRecentShifts(20); if s == nil { return []domain.Shift{} }; return s }

// ======== SYNC ========

func (a *App) GetSyncStatus() domain.SyncStatus { return a.syncRepo.GetStatus() }
func (a *App) GetRecentSyncEvents() []domain.SyncEvent { e, _ := a.syncRepo.ListRecent(50); if e == nil { return []domain.SyncEvent{} }; return e }

func (a *App) RetrySync() {
	if !a.syncWorker.IsRunning() { a.syncWorker.Start() }; a.syncWorker.RetryNow()
}

func (a *App) RetrySingleEvent(eventID string) { a.syncRepo.ResetToRetry(eventID); a.syncWorker.RetryNow() }

func (a *App) RetryAllFailed() int {
	n, _ := a.syncRepo.ResetAllFailed(); if n > 0 { a.syncWorker.RetryNow() }; return n
}

func (a *App) CleanupSyncQueue() int {
	n, _ := a.syncRepo.CleanupOldSynced(7); return n
}

func (a *App) RefreshCatalogAndStock() string {
	products, err := a.apiClient.FetchProducts()
	if err != nil { return fmt.Sprintf("Catalog failed: %v", err) }
	a.prodRepo.UpsertMany(products)
	sess, _ := a.sessRepo.Get()
	if sess != nil && sess.BranchID != "" {
		stock, err := a.apiClient.FetchInventory(sess.BranchID)
		if err != nil { return fmt.Sprintf("%d products synced, stock failed: %v", len(products), err) }
		for _, s := range stock { a.stockRepo.SetStock(s.ProductID, s.QuantityOnHand) }
		a.sessRepo.SetConfig("stock_synced", "true")
		return fmt.Sprintf("%d products, %d stock levels synced", len(products), len(stock))
	}
	return fmt.Sprintf("%d products synced", len(products))
}

// ======== NETWORK ========

func (a *App) GetNetworkState() domain.NetworkState {
	syncStatus := a.syncRepo.GetStatus()
	online := a.apiClient.CheckOnline()
	authValid := a.sessRepo.GetConfig("auth_valid") != "false"
	state := domain.NetworkState{Online: online, PendingSync: syncStatus.PendingCount, FailedSync: syncStatus.FailedCount, AuthValid: authValid}
	switch {
	case !authValid: state.Status = "auth_expired"
	case !online: state.Status = "offline"
	case syncStatus.FailedCount > 0: state.Status = "error"
	case syncStatus.PendingCount > 0: state.Status = "pending"
	default: state.Status = "synced"
	}
	return state
}

// ======== DEVICE INFO ========

func (a *App) GetDeviceInfo() domain.DeviceInfo {
	sess, _ := a.sessRepo.Get()
	if sess == nil { return domain.DeviceInfo{AppVersion: appVersion} }
	return domain.DeviceInfo{
		UserName: sess.UserName, UserRole: sess.UserRole,
		TenantName: sess.TenantName, BranchName: sess.BranchName,
		DeviceCode: sess.DeviceCode, DeviceID: sess.DeviceID,
		BackendURL: a.sessRepo.GetConfig("backend_url"), AppVersion: appVersion,
		IsDeviceRegistered: a.sessRepo.GetConfig("device_registered") == "true",
		ProductCount: a.prodRepo.Count(), StockSynced: a.sessRepo.GetConfig("stock_synced") == "true",
		StrictStockMode: a.GetStrictStockMode(),
	}
}

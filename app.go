package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"shelfer-pos/internal/api"
	localdb "shelfer-pos/internal/db"
	"shelfer-pos/internal/domain"
	"shelfer-pos/internal/repository"
	"shelfer-pos/internal/service"
	"shelfer-pos/internal/sync"
)

const appVersion = "1.0.0"

type App struct {
	ctx        context.Context
	db         *sql.DB
	sessRepo   *repository.SessionRepo
	prodRepo   *repository.ProductRepo
	stockRepo  *repository.StockRepo
	saleRepo   *repository.SaleRepo
	syncRepo   *repository.SyncRepo
	checkout   *service.CheckoutService
	apiClient  *api.Client
	syncWorker *sync.Worker
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	db, err := localdb.Open()
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	a.db = db

	a.sessRepo = repository.NewSessionRepo(db)
	a.prodRepo = repository.NewProductRepo(db)
	a.stockRepo = repository.NewStockRepo(db)
	a.saleRepo = repository.NewSaleRepo(db)
	a.syncRepo = repository.NewSyncRepo(db)
	a.checkout = service.NewCheckoutService(a.saleRepo, a.stockRepo, a.syncRepo, a.sessRepo)
	a.apiClient = api.NewClient(a.sessRepo)
	a.syncWorker = sync.NewWorker(a.syncRepo, a.sessRepo, a.apiClient)

	// Resume sync if we have a complete session
	if sess, _ := a.sessRepo.Get(); sess != nil && sess.DeviceID != "" && sess.BranchID != "" {
		a.syncWorker.Start()
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.syncWorker != nil {
		a.syncWorker.Stop()
	}
	if a.db != nil {
		a.db.Close()
	}
}

// ======== AUTH ========

func (a *App) GetSession() *domain.Session {
	s, _ := a.sessRepo.Get()
	return s
}

func (a *App) GetSetupState() domain.SetupState {
	sess, _ := a.sessRepo.Get()
	if sess == nil || sess.UserID == "" {
		return domain.SetupState{SetupMessage: "Please sign in"}
	}

	state := domain.SetupState{IsLoggedIn: true}

	if sess.BranchID == "" {
		state.NeedsBranchSelect = true
		state.SetupMessage = "Select your branch"
		return state
	}

	registered := a.sessRepo.GetConfig("device_registered")
	if registered != "true" {
		state.NeedsDeviceSetup = true
		state.SetupMessage = "Registering device..."
		return state
	}

	state.IsReady = true
	return state
}

func (a *App) Login(backendURL, email, password string) (*domain.Session, error) {
	a.sessRepo.SetConfig("backend_url", backendURL)

	session, err := a.apiClient.Login(backendURL, email, password)
	if err != nil {
		return nil, err
	}

	session.UserName = a.apiClient.FetchUserName(session.AccessToken, session.UserID)

	// Detect branches
	branches, _ := a.apiClient.FetchBranches(session.AccessToken)
	if len(branches) == 1 {
		session.BranchID = branches[0].ID
		session.BranchName = branches[0].Name
	}
	if len(branches) > 0 {
		session.TenantName = "Store" // Will be enriched by branch context
	}

	a.sessRepo.Save(session)
	a.sessRepo.SetConfig("auth_valid", "true")

	return session, nil
}

func (a *App) GetBranches() []domain.BranchInfo {
	sess, _ := a.sessRepo.Get()
	if sess == nil {
		return nil
	}
	branches, _ := a.apiClient.FetchBranches(sess.AccessToken)
	return branches
}

func (a *App) SelectBranch(branchID, branchName string) error {
	sess, _ := a.sessRepo.Get()
	if sess == nil {
		return fmt.Errorf("no session")
	}
	sess.BranchID = branchID
	sess.BranchName = branchName
	return a.sessRepo.Save(sess)
}

// RegisterDevice registers this device with the backend against the selected branch.
func (a *App) RegisterDevice() error {
	sess, _ := a.sessRepo.Get()
	if sess == nil || sess.BranchID == "" {
		return fmt.Errorf("no session or branch")
	}

	// Check if already registered
	if a.sessRepo.GetConfig("device_registered") == "true" && sess.DeviceID != "" {
		return nil
	}

	deviceCode := fmt.Sprintf("POS-%s", sess.UserID[:8])
	deviceID, err := a.apiClient.RegisterDevice(sess.BranchID, deviceCode, appVersion)
	if err != nil {
		return fmt.Errorf("register device: %w", err)
	}

	sess.DeviceID = deviceID
	sess.DeviceCode = deviceCode
	a.sessRepo.Save(sess)
	a.sessRepo.SetConfig("device_registered", "true")

	log.Printf("Device registered: %s (%s)", deviceID, deviceCode)
	return nil
}

// CompleteSetup does device registration + initial data sync. Called after branch selection.
func (a *App) CompleteSetup() (string, error) {
	// Register device
	if err := a.RegisterDevice(); err != nil {
		return "", fmt.Errorf("device registration failed: %w", err)
	}

	// Download catalog
	products, err := a.apiClient.FetchProducts()
	if err != nil {
		return "", fmt.Errorf("catalog download failed: %w", err)
	}
	a.prodRepo.UpsertMany(products)

	// Download inventory
	sess, _ := a.sessRepo.Get()
	stock, err := a.apiClient.FetchInventory(sess.BranchID)
	if err != nil {
		log.Printf("Warning: inventory fetch failed: %v", err)
		// Continue — products are more important than stock for first setup
	} else {
		for _, s := range stock {
			a.stockRepo.SetStock(s.ProductID, s.QuantityOnHand)
		}
		a.sessRepo.SetConfig("stock_synced", "true")
	}

	// Start sync worker
	a.syncWorker.Start()

	msg := fmt.Sprintf("Ready! %d products loaded", len(products))
	if len(stock) > 0 {
		msg += fmt.Sprintf(", %d stock levels synced", len(stock))
	}

	return msg, nil
}

func (a *App) Logout() {
	a.syncWorker.Stop()
	a.sessRepo.Clear()
	a.sessRepo.SetConfig("device_registered", "false")
	a.sessRepo.SetConfig("stock_synced", "false")
	a.sessRepo.SetConfig("auth_valid", "")
}

// ======== PRODUCTS ========

func (a *App) SearchProducts(query string) []domain.Product {
	products, _ := a.prodRepo.Search(query)
	if products == nil {
		return []domain.Product{}
	}
	return products
}

func (a *App) GetProductByBarcode(barcode string) *domain.Product {
	p, _ := a.prodRepo.GetByBarcode(barcode)
	return p
}

func (a *App) GetProductCount() int {
	return a.prodRepo.Count()
}

// ======== CHECKOUT ========

func (a *App) CompleteSale(input service.CompleteSaleInput) (*domain.Sale, error) {
	return a.checkout.CompleteSale(input)
}

// GenerateReceipt creates printable receipt data for a sale.
func (a *App) GenerateReceipt(saleID string) *domain.ReceiptData {
	sales, _ := a.saleRepo.ListRecent(100)
	var sale *domain.Sale
	for _, s := range sales {
		if s.ID == saleID {
			sale = &s
			break
		}
	}
	if sale == nil {
		return nil
	}

	items, _ := a.saleRepo.GetItems(saleID)
	sale.Items = items

	sess, _ := a.sessRepo.Get()
	if sess == nil {
		sess = &domain.Session{TenantName: "Store", BranchName: "Branch", UserName: "Cashier"}
	}

	return service.GenerateReceipt(sale, sess)
}

// FormatReceiptText returns plain text receipt for printing.
func (a *App) FormatReceiptText(saleID string) string {
	receipt := a.GenerateReceipt(saleID)
	if receipt == nil {
		return ""
	}
	return service.FormatReceiptText(receipt)
}

// ======== SALES ========

func (a *App) GetRecentSales() []domain.Sale {
	sales, _ := a.saleRepo.ListRecent(50)
	if sales == nil {
		return []domain.Sale{}
	}
	return sales
}

func (a *App) GetSaleItems(saleID string) []domain.SaleItem {
	items, _ := a.saleRepo.GetItems(saleID)
	if items == nil {
		return []domain.SaleItem{}
	}
	return items
}

// ======== STOCK ========

func (a *App) GetStockQuantity(productID string) int {
	return a.stockRepo.GetQuantity(productID)
}

// ======== SYNC ========

func (a *App) GetSyncStatus() domain.SyncStatus {
	return a.syncRepo.GetStatus()
}

func (a *App) GetRecentSyncEvents() []domain.SyncEvent {
	events, _ := a.syncRepo.ListRecent(50)
	if events == nil {
		return []domain.SyncEvent{}
	}
	return events
}

func (a *App) RetrySync() {
	if !a.syncWorker.IsRunning() {
		a.syncWorker.Start()
	}
	a.syncWorker.RetryNow()
}

func (a *App) RefreshCatalogAndStock() string {
	products, err := a.apiClient.FetchProducts()
	if err != nil {
		return fmt.Sprintf("Catalog failed: %v", err)
	}
	a.prodRepo.UpsertMany(products)

	sess, _ := a.sessRepo.Get()
	if sess != nil && sess.BranchID != "" {
		stock, err := a.apiClient.FetchInventory(sess.BranchID)
		if err != nil {
			return fmt.Sprintf("%d products synced, stock failed: %v", len(products), err)
		}
		for _, s := range stock {
			a.stockRepo.SetStock(s.ProductID, s.QuantityOnHand)
		}
		return fmt.Sprintf("%d products, %d stock levels synced", len(products), len(stock))
	}

	return fmt.Sprintf("%d products synced", len(products))
}

// ======== NETWORK STATE ========

func (a *App) GetNetworkState() domain.NetworkState {
	syncStatus := a.syncRepo.GetStatus()
	online := a.apiClient.CheckOnline()
	authValid := a.sessRepo.GetConfig("auth_valid") != "false"

	state := domain.NetworkState{
		Online:      online,
		PendingSync: syncStatus.PendingCount,
		FailedSync:  syncStatus.FailedCount,
		AuthValid:   authValid,
	}

	switch {
	case !authValid:
		state.Status = "auth_expired"
	case !online:
		state.Status = "offline"
	case syncStatus.FailedCount > 0:
		state.Status = "error"
	case syncStatus.PendingCount > 0:
		state.Status = "pending"
	default:
		state.Status = "synced"
	}

	return state
}

// ======== DEVICE INFO ========

func (a *App) GetDeviceInfo() domain.DeviceInfo {
	sess, _ := a.sessRepo.Get()
	if sess == nil {
		return domain.DeviceInfo{AppVersion: appVersion}
	}
	return domain.DeviceInfo{
		UserName:           sess.UserName,
		UserRole:           sess.UserRole,
		TenantName:         sess.TenantName,
		BranchName:         sess.BranchName,
		DeviceCode:         sess.DeviceCode,
		DeviceID:           sess.DeviceID,
		BackendURL:         a.sessRepo.GetConfig("backend_url"),
		AppVersion:         appVersion,
		IsDeviceRegistered: a.sessRepo.GetConfig("device_registered") == "true",
		ProductCount:       a.prodRepo.Count(),
		StockSynced:        a.sessRepo.GetConfig("stock_synced") == "true",
	}
}

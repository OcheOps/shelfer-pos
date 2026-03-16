package domain

type Product struct {
	ID           string  `json:"id"`
	SKU          string  `json:"sku"`
	Barcode      string  `json:"barcode"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	BasePrice    float64 `json:"base_price"`
	CostPrice    float64 `json:"cost_price"`
	ReorderLevel int     `json:"reorder_level"`
	IsActive     bool    `json:"is_active"`
}

type StockLevel struct {
	ProductID      string `json:"product_id"`
	QuantityOnHand int    `json:"quantity_on_hand"`
}

type CartItem struct {
	Product  Product `json:"product"`
	Quantity int     `json:"quantity"`
	Total    float64 `json:"total"`
}

type Sale struct {
	ID            string     `json:"id"`
	ExternalRef   string     `json:"external_ref"`
	CashierID     string     `json:"cashier_id"`
	TotalAmount   float64    `json:"total_amount"`
	PaymentMethod string     `json:"payment_method"`
	Status        string     `json:"status"`
	SoldAt        string     `json:"sold_at"`
	CreatedAt     string     `json:"created_at"`
	Items         []SaleItem `json:"items"`
	SyncStatus    string     `json:"sync_status"`
}

type SaleItem struct {
	ID          string  `json:"id"`
	SaleID      string  `json:"sale_id"`
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	LineTotal   float64 `json:"line_total"`
}

type SyncEvent struct {
	ID           string  `json:"id"`
	EventID      string  `json:"event_id"`
	EventType    string  `json:"event_type"`
	PayloadJSON  string  `json:"payload_json"`
	Status       string  `json:"status"`
	ErrorMessage string  `json:"error_message"`
	CreatedAt    string  `json:"created_at"`
	SyncedAt     *string `json:"synced_at"`
}

type Session struct {
	UserID       string `json:"user_id"`
	UserName     string `json:"user_name"`
	UserRole     string `json:"user_role"`
	TenantID     string `json:"tenant_id"`
	TenantName   string `json:"tenant_name"`
	BranchID     string `json:"branch_id"`
	BranchName   string `json:"branch_name"`
	DeviceID     string `json:"device_id"`
	DeviceCode   string `json:"device_code"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type SyncStatus struct {
	PendingCount  int    `json:"pending_count"`
	FailedCount   int    `json:"failed_count"`
	SyncedCount   int    `json:"synced_count"`
	LastSyncTime  string `json:"last_sync_time"`
	LastHeartbeat string `json:"last_heartbeat"`
	QueueSize     int    `json:"queue_size"`
}

type DeviceInfo struct {
	UserName           string `json:"user_name"`
	UserRole           string `json:"user_role"`
	TenantName         string `json:"tenant_name"`
	BranchName         string `json:"branch_name"`
	DeviceCode         string `json:"device_code"`
	DeviceID           string `json:"device_id"`
	BackendURL         string `json:"backend_url"`
	AppVersion         string `json:"app_version"`
	IsDeviceRegistered bool   `json:"is_device_registered"`
	ProductCount       int    `json:"product_count"`
	StockSynced        bool   `json:"stock_synced"`
	StrictStockMode    bool   `json:"strict_stock_mode"`
}

type BranchInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type NetworkState struct {
	Online      bool   `json:"online"`
	PendingSync int    `json:"pending_sync"`
	FailedSync  int    `json:"failed_sync"`
	AuthValid   bool   `json:"auth_valid"`
	Status      string `json:"status"`
}

type SetupState struct {
	IsLoggedIn        bool   `json:"is_logged_in"`
	NeedsBranchSelect bool   `json:"needs_branch_select"`
	NeedsDeviceSetup  bool   `json:"needs_device_setup"`
	IsReady           bool   `json:"is_ready"`
	SetupMessage      string `json:"setup_message"`
}

type ReceiptData struct {
	StoreName     string        `json:"store_name"`
	BranchName    string        `json:"branch_name"`
	SaleRef       string        `json:"sale_ref"`
	CashierName   string        `json:"cashier_name"`
	DateTime      string        `json:"date_time"`
	Items         []ReceiptItem `json:"items"`
	Subtotal      float64       `json:"subtotal"`
	Total         float64       `json:"total"`
	PaymentMethod string        `json:"payment_method"`
	ItemCount     int           `json:"item_count"`
}

type ReceiptItem struct {
	Name  string  `json:"name"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
	Total float64 `json:"total"`
}

type LowStockItem struct {
	ProductID      string `json:"product_id"`
	ProductName    string `json:"product_name"`
	SKU            string `json:"sku"`
	ReorderLevel   int    `json:"reorder_level"`
	QuantityOnHand int    `json:"quantity_on_hand"`
}

type StockSearchResult struct {
	ProductID      string  `json:"product_id"`
	Name           string  `json:"name"`
	SKU            string  `json:"sku"`
	Barcode        string  `json:"barcode"`
	Price          float64 `json:"price"`
	ReorderLevel   int     `json:"reorder_level"`
	QuantityOnHand int     `json:"quantity_on_hand"`
}

type StockCheckResult struct {
	ProductID   string `json:"product_id"`
	ProductName string `json:"product_name"`
	Available   int    `json:"available"`
	Requested   int    `json:"requested"`
	Sufficient  bool   `json:"sufficient"`
}

// Phase 4

type Shift struct {
	ID             string  `json:"id"`
	CashierID      string  `json:"cashier_id"`
	CashierName    string  `json:"cashier_name"`
	OpenedAt       string  `json:"opened_at"`
	ClosedAt       *string `json:"closed_at"`
	OpeningCash    float64 `json:"opening_cash"`
	ClosingCash    float64 `json:"closing_cash"`
	TotalSales     float64 `json:"total_sales"`
	SaleCount      int     `json:"sale_count"`
	CashDifference float64 `json:"cash_difference"`
	Notes          string  `json:"notes"`
	Status         string  `json:"status"` // open, closed
}

type DailySummaryLocal struct {
	Date         string  `json:"date"`
	TotalSales   int     `json:"total_sales"`
	TotalRevenue float64 `json:"total_revenue"`
	CashSales    float64 `json:"cash_sales"`
	CardSales    float64 `json:"card_sales"`
	MobileSales  float64 `json:"mobile_sales"`
}

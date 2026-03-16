export namespace domain {
	
	export class BranchInfo {
	    id: string;
	    name: string;
	    code: string;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.code = source["code"];
	    }
	}
	export class DailySummaryLocal {
	    date: string;
	    total_sales: number;
	    total_revenue: number;
	    cash_sales: number;
	    card_sales: number;
	    mobile_sales: number;
	
	    static createFrom(source: any = {}) {
	        return new DailySummaryLocal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.total_sales = source["total_sales"];
	        this.total_revenue = source["total_revenue"];
	        this.cash_sales = source["cash_sales"];
	        this.card_sales = source["card_sales"];
	        this.mobile_sales = source["mobile_sales"];
	    }
	}
	export class DeviceInfo {
	    user_name: string;
	    user_role: string;
	    tenant_name: string;
	    branch_name: string;
	    device_code: string;
	    device_id: string;
	    backend_url: string;
	    app_version: string;
	    is_device_registered: boolean;
	    product_count: number;
	    stock_synced: boolean;
	    strict_stock_mode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DeviceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user_name = source["user_name"];
	        this.user_role = source["user_role"];
	        this.tenant_name = source["tenant_name"];
	        this.branch_name = source["branch_name"];
	        this.device_code = source["device_code"];
	        this.device_id = source["device_id"];
	        this.backend_url = source["backend_url"];
	        this.app_version = source["app_version"];
	        this.is_device_registered = source["is_device_registered"];
	        this.product_count = source["product_count"];
	        this.stock_synced = source["stock_synced"];
	        this.strict_stock_mode = source["strict_stock_mode"];
	    }
	}
	export class LowStockItem {
	    product_id: string;
	    product_name: string;
	    sku: string;
	    reorder_level: number;
	    quantity_on_hand: number;
	
	    static createFrom(source: any = {}) {
	        return new LowStockItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.sku = source["sku"];
	        this.reorder_level = source["reorder_level"];
	        this.quantity_on_hand = source["quantity_on_hand"];
	    }
	}
	export class NetworkState {
	    online: boolean;
	    pending_sync: number;
	    failed_sync: number;
	    auth_valid: boolean;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new NetworkState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.online = source["online"];
	        this.pending_sync = source["pending_sync"];
	        this.failed_sync = source["failed_sync"];
	        this.auth_valid = source["auth_valid"];
	        this.status = source["status"];
	    }
	}
	export class Product {
	    id: string;
	    sku: string;
	    barcode: string;
	    name: string;
	    category: string;
	    base_price: number;
	    cost_price: number;
	    reorder_level: number;
	    is_active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Product(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sku = source["sku"];
	        this.barcode = source["barcode"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.base_price = source["base_price"];
	        this.cost_price = source["cost_price"];
	        this.reorder_level = source["reorder_level"];
	        this.is_active = source["is_active"];
	    }
	}
	export class ReceiptItem {
	    name: string;
	    qty: number;
	    price: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new ReceiptItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.qty = source["qty"];
	        this.price = source["price"];
	        this.total = source["total"];
	    }
	}
	export class ReceiptData {
	    store_name: string;
	    branch_name: string;
	    sale_ref: string;
	    cashier_name: string;
	    date_time: string;
	    items: ReceiptItem[];
	    subtotal: number;
	    total: number;
	    payment_method: string;
	    item_count: number;
	
	    static createFrom(source: any = {}) {
	        return new ReceiptData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.store_name = source["store_name"];
	        this.branch_name = source["branch_name"];
	        this.sale_ref = source["sale_ref"];
	        this.cashier_name = source["cashier_name"];
	        this.date_time = source["date_time"];
	        this.items = this.convertValues(source["items"], ReceiptItem);
	        this.subtotal = source["subtotal"];
	        this.total = source["total"];
	        this.payment_method = source["payment_method"];
	        this.item_count = source["item_count"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SaleItem {
	    id: string;
	    sale_id: string;
	    product_id: string;
	    product_name: string;
	    quantity: number;
	    unit_price: number;
	    line_total: number;
	
	    static createFrom(source: any = {}) {
	        return new SaleItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sale_id = source["sale_id"];
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.quantity = source["quantity"];
	        this.unit_price = source["unit_price"];
	        this.line_total = source["line_total"];
	    }
	}
	export class Sale {
	    id: string;
	    external_ref: string;
	    cashier_id: string;
	    total_amount: number;
	    payment_method: string;
	    status: string;
	    sold_at: string;
	    created_at: string;
	    items: SaleItem[];
	    sync_status: string;
	
	    static createFrom(source: any = {}) {
	        return new Sale(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.external_ref = source["external_ref"];
	        this.cashier_id = source["cashier_id"];
	        this.total_amount = source["total_amount"];
	        this.payment_method = source["payment_method"];
	        this.status = source["status"];
	        this.sold_at = source["sold_at"];
	        this.created_at = source["created_at"];
	        this.items = this.convertValues(source["items"], SaleItem);
	        this.sync_status = source["sync_status"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Session {
	    user_id: string;
	    user_name: string;
	    user_role: string;
	    tenant_id: string;
	    tenant_name: string;
	    branch_id: string;
	    branch_name: string;
	    device_id: string;
	    device_code: string;
	    access_token: string;
	    refresh_token: string;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user_id = source["user_id"];
	        this.user_name = source["user_name"];
	        this.user_role = source["user_role"];
	        this.tenant_id = source["tenant_id"];
	        this.tenant_name = source["tenant_name"];
	        this.branch_id = source["branch_id"];
	        this.branch_name = source["branch_name"];
	        this.device_id = source["device_id"];
	        this.device_code = source["device_code"];
	        this.access_token = source["access_token"];
	        this.refresh_token = source["refresh_token"];
	    }
	}
	export class SetupState {
	    is_logged_in: boolean;
	    needs_branch_select: boolean;
	    needs_device_setup: boolean;
	    is_ready: boolean;
	    setup_message: string;
	
	    static createFrom(source: any = {}) {
	        return new SetupState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.is_logged_in = source["is_logged_in"];
	        this.needs_branch_select = source["needs_branch_select"];
	        this.needs_device_setup = source["needs_device_setup"];
	        this.is_ready = source["is_ready"];
	        this.setup_message = source["setup_message"];
	    }
	}
	export class Shift {
	    id: string;
	    cashier_id: string;
	    cashier_name: string;
	    opened_at: string;
	    closed_at?: string;
	    opening_cash: number;
	    closing_cash: number;
	    total_sales: number;
	    sale_count: number;
	    cash_difference: number;
	    notes: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new Shift(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.cashier_id = source["cashier_id"];
	        this.cashier_name = source["cashier_name"];
	        this.opened_at = source["opened_at"];
	        this.closed_at = source["closed_at"];
	        this.opening_cash = source["opening_cash"];
	        this.closing_cash = source["closing_cash"];
	        this.total_sales = source["total_sales"];
	        this.sale_count = source["sale_count"];
	        this.cash_difference = source["cash_difference"];
	        this.notes = source["notes"];
	        this.status = source["status"];
	    }
	}
	export class StockCheckResult {
	    product_id: string;
	    product_name: string;
	    available: number;
	    requested: number;
	    sufficient: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StockCheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.available = source["available"];
	        this.requested = source["requested"];
	        this.sufficient = source["sufficient"];
	    }
	}
	export class StockSearchResult {
	    product_id: string;
	    name: string;
	    sku: string;
	    barcode: string;
	    price: number;
	    reorder_level: number;
	    quantity_on_hand: number;
	
	    static createFrom(source: any = {}) {
	        return new StockSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.name = source["name"];
	        this.sku = source["sku"];
	        this.barcode = source["barcode"];
	        this.price = source["price"];
	        this.reorder_level = source["reorder_level"];
	        this.quantity_on_hand = source["quantity_on_hand"];
	    }
	}
	export class SyncEvent {
	    id: string;
	    event_id: string;
	    event_type: string;
	    payload_json: string;
	    status: string;
	    error_message: string;
	    created_at: string;
	    synced_at?: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.event_id = source["event_id"];
	        this.event_type = source["event_type"];
	        this.payload_json = source["payload_json"];
	        this.status = source["status"];
	        this.error_message = source["error_message"];
	        this.created_at = source["created_at"];
	        this.synced_at = source["synced_at"];
	    }
	}
	export class SyncStatus {
	    pending_count: number;
	    failed_count: number;
	    synced_count: number;
	    last_sync_time: string;
	    last_heartbeat: string;
	    queue_size: number;
	
	    static createFrom(source: any = {}) {
	        return new SyncStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pending_count = source["pending_count"];
	        this.failed_count = source["failed_count"];
	        this.synced_count = source["synced_count"];
	        this.last_sync_time = source["last_sync_time"];
	        this.last_heartbeat = source["last_heartbeat"];
	        this.queue_size = source["queue_size"];
	    }
	}

}

export namespace service {
	
	export class CartItemInput {
	    product_id: string;
	    product_name: string;
	    quantity: number;
	    unit_price: number;
	
	    static createFrom(source: any = {}) {
	        return new CartItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.product_id = source["product_id"];
	        this.product_name = source["product_name"];
	        this.quantity = source["quantity"];
	        this.unit_price = source["unit_price"];
	    }
	}
	export class CompleteSaleInput {
	    items: CartItemInput[];
	    payment_method: string;
	
	    static createFrom(source: any = {}) {
	        return new CompleteSaleInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CartItemInput);
	        this.payment_method = source["payment_method"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}


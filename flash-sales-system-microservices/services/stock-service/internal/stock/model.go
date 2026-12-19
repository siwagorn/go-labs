package stock

type SyncStockRequest struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type ReserveRequest struct {
	OrderID    string `json:"order_id"`
	SKU        string `json:"sku"`
	Qty        int    `json:"qty"`
	TTLSeconds int    `json:"ttl_seconds,omitempty"` // default 600s (10 นาที)
}

type ReleaseRequest struct {
	OrderID string `json:"order_id"`
	SKU     string `json:"sku"`
}

type StockResponse struct {
	SKU       string `json:"sku"`
	Available int64  `json:"available"`
}

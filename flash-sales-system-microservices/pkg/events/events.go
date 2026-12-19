package events

import "time"

const (
	StreamName = "FLASH_SALE"

	SubjectOrderCreated      = "order.created"
	SubjectOrderCancelled    = "order.cancelled"
	SubjectStockReserved     = "stock.reserved"
	SubjectStockInsufficient = "stock.insufficient"
	SubjectStockReleased     = "stock.released"
)

type OrderCreatedEvent struct {
	EventID   string    `json:"event_id"`
	RequestID string    `json:"request_id"`
	OrderID   string    `json:"order_id"`
	UserID    string    `json:"user_id"`
	SKU       string    `json:"sku"`
	Qty       int       `json:"qty"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderCancelledEvent struct {
	EventID   string    `json:"event_id"`
	RequestID string    `json:"request_id"`
	OrderID   string    `json:"order_id"`
	SKU       string    `json:"sku"`
	Qty       int       `json:"qty"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type StockReservedEvent struct {
	EventID   string    `json:"event_id"`
	RequestID string    `json:"request_id"`
	OrderID   string    `json:"order_id"`
	SKU       string    `json:"sku"`
	Qty       int       `json:"qty"`
	CreatedAt time.Time `json:"created_at"`
}

type StockInsufficientEvent struct {
	EventID   string    `json:"event_id"`
	RequestID string    `json:"request_id"`
	OrderID   string    `json:"order_id"`
	SKU       string    `json:"sku"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type StockReleasedEvent struct {
	EventID   string    `json:"event_id"`
	RequestID string    `json:"request_id"`
	OrderID   string    `json:"order_id"`
	SKU       string    `json:"sku"`
	CreatedAt time.Time `json:"created_at"`
}

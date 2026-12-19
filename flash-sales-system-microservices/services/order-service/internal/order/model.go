package order

import "time"

const (
	StatusPendingStock = "PENDING_STOCK"
	StatusReserved     = "RESERVED"
	StatusOutOfStock   = "OUT_OF_STOCK"
	StatusPaid         = "PAID"
	StatusCancelled    = "CANCELLED"
)

type Order struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	SKU            string    `json:"sku"`
	Qty            int       `json:"qty"`
	UnitPrice      float64   `json:"unit_price"`
	Status         string    `json:"status"`
	IdempotencyKey string    `json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateOrderRequest struct {
	UserID    string  `json:"user_id"`
	SKU       string  `json:"sku"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
}

package product

import "time"

type FlashSale struct {
	Active    bool      `bson:"active" json:"active"`
	SalePrice float64   `bson:"sale_price" json:"sale_price"`
	StartAt   time.Time `bson:"start_at" json:"start_at"`
	EndAt     time.Time `bson:"end_at" json:"end_at"`
}

type Product struct {
	SKU        string         `bson:"sku" json:"sku"`
	Name       string         `bson:"name" json:"name"`
	Category   string         `bson:"category" json:"category"`
	Price      float64        `bson:"price" json:"price"`
	FlashSale  *FlashSale     `bson:"flash_sale,omitempty" json:"flash_sale,omitempty"`
	Attributes map[string]any `bson:"attributes,omitempty" json:"attributes,omitempty"`
	CreatedAt  time.Time      `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time      `bson:"updated_at" json:"updated_at"`
}

type CreateProductRequest struct {
	SKU        string         `json:"sku"`
	Name       string         `json:"name"`
	Category   string         `json:"category"`
	Price      float64        `json:"price"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

type UpdateFlashSaleRequest struct {
	Active    bool      `json:"active"`
	SalePrice float64   `json:"sale_price"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
}

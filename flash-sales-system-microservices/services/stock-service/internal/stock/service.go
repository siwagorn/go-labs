package stock

import (
	"context"
	"errors"
	"strings"
)

var ErrInvalidInput = errors.New("invalid input")

const defaultHoldTTL = 600 // 10 นาที

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SyncStock(ctx context.Context, req SyncStockRequest) (*StockResponse, error) {
	sku := strings.TrimSpace(req.SKU)
	if sku == "" || req.Qty < 0 {
		return nil, ErrInvalidInput
	}

	if err := s.repo.SetStock(ctx, sku, req.Qty); err != nil {
		return nil, err
	}
	return &StockResponse{SKU: sku, Available: int64(req.Qty)}, nil
}

func (s *Service) GetStock(ctx context.Context, sku string) (*StockResponse, error) {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return nil, ErrInvalidInput
	}

	qty, err := s.repo.GetStock(ctx, sku)
	if err != nil {
		return nil, err
	}
	return &StockResponse{SKU: sku, Available: qty}, nil
}

func (s *Service) Reserve(ctx context.Context, req ReserveRequest) (bool, error) {
	req.OrderID = strings.TrimSpace(req.OrderID)
	req.SKU = strings.TrimSpace(req.SKU)
	if req.OrderID == "" || req.SKU == "" || req.Qty <= 0 {
		return false, ErrInvalidInput
	}

	ttl := req.TTLSeconds
	if ttl <= 0 {
		ttl = defaultHoldTTL
	}
	return s.repo.Reserve(ctx, req.OrderID, req.SKU, req.Qty, ttl)
}

func (s *Service) Release(ctx context.Context, req ReleaseRequest) error {
	req.OrderID = strings.TrimSpace(req.OrderID)
	req.SKU = strings.TrimSpace(req.SKU)
	if req.OrderID == "" || req.SKU == "" {
		return ErrInvalidInput
	}
	return s.repo.Release(ctx, req.OrderID, req.SKU)
}

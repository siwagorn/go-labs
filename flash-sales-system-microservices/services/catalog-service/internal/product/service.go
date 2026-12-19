package product

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	req.SKU = strings.TrimSpace(req.SKU)
	req.Name = strings.TrimSpace(req.Name)
	if req.SKU == "" || req.Name == "" || req.Price <= 0 {
		return nil, ErrInvalidInput
	}

	now := time.Now().UTC()
	p := &Product{
		SKU:        req.SKU,
		Name:       req.Name,
		Category:   req.Category,
		Price:      req.Price,
		Attributes: req.Attributes,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetBySKU(ctx context.Context, sku string) (*Product, error) {
	return s.repo.FindBySKU(ctx, strings.TrimSpace(sku))
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return s.repo.List(ctx)
}

func (s *Service) UpdateFlashSale(ctx context.Context, sku string, req UpdateFlashSaleRequest) (*Product, error) {
	if req.Active && (req.SalePrice <= 0 || !req.EndAt.After(req.StartAt)) {
		return nil, ErrInvalidInput
	}

	fs := &FlashSale{
		Active:    req.Active,
		SalePrice: req.SalePrice,
		StartAt:   req.StartAt.UTC(),
		EndAt:     req.EndAt.UTC(),
	}
	return s.repo.UpdateFlashSale(ctx, strings.TrimSpace(sku), fs)
}

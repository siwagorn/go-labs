package order

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrInvalidState    = errors.New("order cannot be cancelled in current status")
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create สร้างออเดอร์สถานะ PENDING_STOCK พร้อมคืน flag alreadyExisted หากส่ง idempotencyKey ซ้ำ
func (s *Service) Create(ctx context.Context, idempotencyKey string, req CreateOrderRequest) (*Order, bool, error) {
	key := strings.TrimSpace(idempotencyKey)
	req.UserID = strings.TrimSpace(req.UserID)
	req.SKU = strings.TrimSpace(req.SKU)

	if key == "" || req.UserID == "" || req.SKU == "" || req.Qty <= 0 || req.UnitPrice < 0 {
		return nil, false, ErrInvalidInput
	}

	now := time.Now().UTC()
	o := &Order{
		ID:             uuid.NewString(),
		UserID:         req.UserID,
		SKU:            req.SKU,
		Qty:            req.Qty,
		UnitPrice:      req.UnitPrice,
		Status:         StatusPendingStock,
		IdempotencyKey: key,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.repo.Create(ctx, o); err != nil {
		if errors.Is(err, ErrDuplicate) {
			existing, findErr := s.repo.FindByIdempotencyKey(ctx, key)
			if findErr != nil {
				return nil, false, findErr
			}
			return existing, true, nil
		}
		return nil, false, err
	}

	return o, false, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Order, error) {
	if _, err := uuid.Parse(strings.TrimSpace(id)); err != nil {
		return nil, ErrInvalidInput
	}
	return s.repo.FindByID(ctx, strings.TrimSpace(id))
}

func (s *Service) Cancel(ctx context.Context, id string) (*Order, error) {
	o, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o.Status != StatusPendingStock && o.Status != StatusReserved {
		return nil, ErrInvalidState
	}
	return s.repo.UpdateStatus(ctx, o.ID, StatusCancelled)
}

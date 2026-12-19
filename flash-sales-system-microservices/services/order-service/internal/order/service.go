package order

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"flash-sales-system-microservices/pkg/events"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrInvalidState = errors.New("order cannot be cancelled in current status")
)

type Service struct {
	repo Repository
	js   jetstream.JetStream
}

func NewService(repo Repository, js jetstream.JetStream) *Service {
	return &Service{repo: repo, js: js}
}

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

	// Publish order.created เฉพาะตอนสร้างใหม่สำเร็จ
	if s.js != nil {
		if err := s.publish(ctx, events.SubjectOrderCreated, events.OrderCreatedEvent{
			EventID:   uuid.NewString(),
			RequestID: key,
			OrderID:   o.ID,
			UserID:    o.UserID,
			SKU:       o.SKU,
			Qty:       o.Qty,
			CreatedAt: now,
		}); err != nil {
			return nil, false, err
		}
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

	updated, err := s.repo.UpdateStatus(ctx, o.ID, StatusCancelled)
	if err != nil {
		return nil, err
	}

	// Publish order.cancelled เพื่อคืนสต็อก (Compensating Transaction)
	if s.js != nil {
		if err := s.publish(ctx, events.SubjectOrderCancelled, events.OrderCancelledEvent{
			EventID:   uuid.NewString(),
			RequestID: updated.IdempotencyKey,
			OrderID:   updated.ID,
			SKU:       updated.SKU,
			Qty:       updated.Qty,
			Reason:    "cancelled by user",
			CreatedAt: time.Now().UTC(),
		}); err != nil {
			return nil, err
		}
	}

	return updated, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id, status string) (*Order, error) {
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *Service) publish(ctx context.Context, subject string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.js.Publish(ctx, subject, data)
	return err
}

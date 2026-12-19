package stock

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"flash-sales-system-microservices/pkg/events"

	"github.com/nats-io/nats.go/jetstream"
)

type Consumer struct {
	js  jetstream.JetStream
	svc *Service
	log *slog.Logger
}

func NewConsumer(js jetstream.JetStream, svc *Service, log *slog.Logger) *Consumer {
	return &Consumer{js: js, svc: svc, log: log}
}

func (c *Consumer) Start(ctx context.Context) (jetstream.ConsumeContext, error) {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, events.StreamName, jetstream.ConsumerConfig{
		Durable:        "stock-service-consumer",
		FilterSubjects: []string{events.SubjectOrderCreated, events.SubjectOrderCancelled},
		AckPolicy:      jetstream.AckExplicitPolicy,
		AckWait:        10 * time.Second,
		MaxDeliver:     5,
	})
	if err != nil {
		return nil, err
	}

	cc, err := cons.Consume(func(msg jetstream.Msg) {
		switch msg.Subject() {
		case events.SubjectOrderCreated:
			c.handleOrderCreated(msg)
		case events.SubjectOrderCancelled:
			c.handleOrderCancelled(msg)
		default:
			_ = msg.Ack()
		}
	})
	if err != nil {
		return nil, err
	}

	c.log.Info("stock consumer started", "subjects", []string{events.SubjectOrderCreated, events.SubjectOrderCancelled})
	return cc, nil
}

func (c *Consumer) handleOrderCreated(msg jetstream.Msg) {
	var evt events.OrderCreatedEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		c.log.Error("invalid order.created payload", "err", err)
		_ = msg.Term()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	alreadyReserved, err := c.svc.Reserve(ctx, ReserveRequest{
		OrderID: evt.OrderID,
		SKU:     evt.SKU,
		Qty:     evt.Qty,
	})

	if errors.Is(err, ErrInsufficientStock) {
		if pubErr := c.publish(ctx, events.SubjectStockInsufficient, events.StockInsufficientEvent{
			EventID:   evt.EventID,
			RequestID: evt.RequestID,
			OrderID:   evt.OrderID,
			SKU:       evt.SKU,
			Reason:    "insufficient stock",
			CreatedAt: time.Now().UTC(),
		}); pubErr != nil {
			c.log.Error("publish stock.insufficient failed", "order_id", evt.OrderID, "err", pubErr)
			_ = msg.NakWithDelay(2 * time.Second)
			return
		}
		c.log.Info("stock insufficient", "order_id", evt.OrderID, "sku", evt.SKU)
		_ = msg.Ack()
		return
	}

	if err != nil {
		c.log.Error("reserve stock failed, retrying", "order_id", evt.OrderID, "err", err)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	if pubErr := c.publish(ctx, events.SubjectStockReserved, events.StockReservedEvent{
		EventID:   evt.EventID,
		RequestID: evt.RequestID,
		OrderID:   evt.OrderID,
		SKU:       evt.SKU,
		Qty:       evt.Qty,
		CreatedAt: time.Now().UTC(),
	}); pubErr != nil {
		c.log.Error("publish stock.reserved failed", "order_id", evt.OrderID, "err", pubErr)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	c.log.Info("stock reserved", "order_id", evt.OrderID, "sku", evt.SKU, "idempotent_replay", alreadyReserved)
	_ = msg.Ack()
}

func (c *Consumer) handleOrderCancelled(msg jetstream.Msg) {
	var evt events.OrderCancelledEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		c.log.Error("invalid order.cancelled payload", "err", err)
		_ = msg.Term()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := c.svc.Release(ctx, ReleaseRequest{
		OrderID: evt.OrderID,
		SKU:     evt.SKU,
	})
	if err != nil && !errors.Is(err, ErrHoldNotFound) {
		c.log.Error("release stock failed, retrying", "order_id", evt.OrderID, "err", err)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	// ถ้า hold ไม่เจอ (หมดอายุหรือคืนไปแล้ว) ก็แค่ Ack เพื่อกัน retry วน
	if errors.Is(err, ErrHoldNotFound) {
		c.log.Info("hold already released or expired", "order_id", evt.OrderID)
		_ = msg.Ack()
		return
	}

	if pubErr := c.publish(ctx, events.SubjectStockReleased, events.StockReleasedEvent{
		EventID:   evt.EventID,
		RequestID: evt.RequestID,
		OrderID:   evt.OrderID,
		SKU:       evt.SKU,
		CreatedAt: time.Now().UTC(),
	}); pubErr != nil {
		c.log.Error("publish stock.released failed", "order_id", evt.OrderID, "err", pubErr)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	c.log.Info("stock released", "order_id", evt.OrderID, "sku", evt.SKU)
	_ = msg.Ack()
}

func (c *Consumer) publish(ctx context.Context, subject string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = c.js.Publish(ctx, subject, data)
	return err
}

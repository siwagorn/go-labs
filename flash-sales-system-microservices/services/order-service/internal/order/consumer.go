package order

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
		Durable:        "order-service-consumer",
		FilterSubjects: []string{events.SubjectStockReserved, events.SubjectStockInsufficient},
		AckPolicy:      jetstream.AckExplicitPolicy,
		AckWait:        10 * time.Second,
		MaxDeliver:     5,
	})
	if err != nil {
		return nil, err
	}

	cc, err := cons.Consume(func(msg jetstream.Msg) {
		switch msg.Subject() {
		case events.SubjectStockReserved:
			c.handleStockReserved(msg)
		case events.SubjectStockInsufficient:
			c.handleStockInsufficient(msg)
		default:
			_ = msg.Ack()
		}
	})
	if err != nil {
		return nil, err
	}

	c.log.Info("order consumer started", "subjects", []string{events.SubjectStockReserved, events.SubjectStockInsufficient})
	return cc, nil
}

func (c *Consumer) handleStockReserved(msg jetstream.Msg) {
	var evt events.StockReservedEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		c.log.Error("invalid stock.reserved payload", "err", err)
		_ = msg.Term()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// เช็คสถานะปัจจุบันก่อน กัน event มาช้าไปทับ CANCELLED
	existing, err := c.svc.GetByID(ctx, evt.OrderID)
	if errors.Is(err, ErrNotFound) {
		_ = msg.Ack()
		return
	}
	if err != nil {
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}
	if existing.Status != StatusPendingStock {
		c.log.Info("skip stock.reserved, order already moved", "order_id", evt.OrderID, "status", existing.Status)
		_ = msg.Ack()
		return
	}

	if _, err := c.svc.UpdateStatus(ctx, evt.OrderID, StatusReserved); err != nil {
		c.log.Error("update order RESERVED failed, retrying", "order_id", evt.OrderID, "err", err)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	c.log.Info("order updated to RESERVED", "order_id", evt.OrderID)
	_ = msg.Ack()
}

func (c *Consumer) handleStockInsufficient(msg jetstream.Msg) {
	var evt events.StockInsufficientEvent
	if err := json.Unmarshal(msg.Data(), &evt); err != nil {
		c.log.Error("invalid stock.insufficient payload", "err", err)
		_ = msg.Term()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := c.svc.UpdateStatus(ctx, evt.OrderID, StatusOutOfStock); err != nil && !errors.Is(err, ErrNotFound) {
		c.log.Error("update order OUT_OF_STOCK failed, retrying", "order_id", evt.OrderID, "err", err)
		_ = msg.NakWithDelay(2 * time.Second)
		return
	}

	c.log.Info("order updated to OUT_OF_STOCK", "order_id", evt.OrderID)
	_ = msg.Ack()
}

package stock

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var (
	ErrNotFound          = errors.New("stock not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrHoldNotFound      = errors.New("reservation hold not found or already released")
)

type Repository interface {
	SetStock(ctx context.Context, sku string, qty int) error
	GetStock(ctx context.Context, sku string) (int64, error)
	Reserve(ctx context.Context, orderID, sku string, qty, ttlSeconds int) (alreadyReserved bool, err error)
	Release(ctx context.Context, orderID, sku string) error
}

type redisRepository struct {
	rdb *redis.Client
}

func NewRedisRepository(rdb *redis.Client) Repository {
	return &redisRepository{rdb: rdb}
}

func stockKey(sku string) string {
	return fmt.Sprintf("flash:stock:%s", sku)
}

func holdKey(orderID string) string {
	return fmt.Sprintf("flash:hold:%s", orderID)
}

func (r *redisRepository) SetStock(ctx context.Context, sku string, qty int) error {
	return r.rdb.Set(ctx, stockKey(sku), qty, 0).Err()
}

func (r *redisRepository) GetStock(ctx context.Context, sku string) (int64, error) {
	val, err := r.rdb.Get(ctx, stockKey(sku)).Int64()
	if errors.Is(err, redis.Nil) {
		return 0, ErrNotFound
	}
	return val, err
}

func (r *redisRepository) Reserve(ctx context.Context, orderID, sku string, qty, ttlSeconds int) (bool, error) {
	res, err := reserveScript.Run(ctx, r.rdb, []string{stockKey(sku), holdKey(orderID)}, qty, ttlSeconds, sku).Int()
	if err != nil {
		return false, err
	}

	switch res {
	case 1:
		return false, nil
	case 2:
		return true, nil
	default:
		return false, ErrInsufficientStock
	}
}

func (r *redisRepository) Release(ctx context.Context, orderID, sku string) error {
	res, err := releaseScript.Run(ctx, r.rdb, []string{stockKey(sku), holdKey(orderID)}).Int()
	if err != nil {
		return err
	}
	if res == 0 {
		return ErrHoldNotFound
	}
	return nil
}

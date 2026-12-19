package order

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("order not found")
	ErrDuplicate = errors.New("duplicate idempotency key")
)

type Repository interface {
	Create(ctx context.Context, o *Order) error
	FindByID(ctx context.Context, id string) (*Order, error)
	FindByIdempotencyKey(ctx context.Context, key string) (*Order, error)
	UpdateStatus(ctx context.Context, id, status string) (*Order, error)
}

type postgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) Repository {
	return &postgresRepository{pool: pool}
}

func (r *postgresRepository) Create(ctx context.Context, o *Order) error {
	query := `
		INSERT INTO orders (id, user_id, sku, qty, unit_price, status, idempotency_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.pool.Exec(ctx, query,
		o.ID, o.UserID, o.SKU, o.Qty, o.UnitPrice, o.Status, o.IdempotencyKey, o.CreatedAt, o.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (r *postgresRepository) FindByID(ctx context.Context, id string) (*Order, error) {
	query := `
		SELECT id, user_id, sku, qty, unit_price, status, idempotency_key, created_at, updated_at
		FROM orders
		WHERE id = $1
	`
	var o Order
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&o.ID, &o.UserID, &o.SKU, &o.Qty, &o.UnitPrice, &o.Status, &o.IdempotencyKey, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *postgresRepository) FindByIdempotencyKey(ctx context.Context, key string) (*Order, error) {
	query := `
		SELECT id, user_id, sku, qty, unit_price, status, idempotency_key, created_at, updated_at
		FROM orders
		WHERE idempotency_key = $1
	`
	var o Order
	err := r.pool.QueryRow(ctx, query, key).Scan(
		&o.ID, &o.UserID, &o.SKU, &o.Qty, &o.UnitPrice, &o.Status, &o.IdempotencyKey, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *postgresRepository) UpdateStatus(ctx context.Context, id, status string) (*Order, error) {
	query := `
		UPDATE orders
		SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, sku, qty, unit_price, status, idempotency_key, created_at, updated_at
	`
	var o Order
	err := r.pool.QueryRow(ctx, query, id, status).Scan(
		&o.ID, &o.UserID, &o.SKU, &o.Qty, &o.UnitPrice, &o.Status, &o.IdempotencyKey, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

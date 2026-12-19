package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flash-sales-system-microservices/pkg/logger"
	"flash-sales-system-microservices/services/order-service/internal/order"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	log := logger.New("order-service")

	_ = godotenv.Load("../../.env")

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		user := getenv("POSTGRES_USER", "postgres")
		pass := getenv("POSTGRES_PASSWORD", "secretpass")
		db := getenv("POSTGRES_DB", "order_db")
		port := getenv("POSTGRES_PORT", "5432")
		dsn = fmt.Sprintf("postgres://%s:%s@localhost:%s/%s?sslmode=disable", user, pass, port, db)
	}
	httpPort := getenv("ORDER_PORT", "8083")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Error("postgres pool failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Error("postgres ping failed", "err", err)
		os.Exit(1)
	}

	repo := order.NewPostgresRepository(pool)
	svc := order.NewService(repo)
	handler := order.NewHandler(svc)

	app := fiber.New()
	app.Use(recover.New())

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "order-service"})
	})

	api := app.Group("/api/v1")
	handler.RegisterRoutes(api)

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Info("shutting down order-service")
		_ = app.ShutdownWithTimeout(5 * time.Second)
	}()

	log.Info("order-service listening", "port", httpPort)
	if err := app.Listen(":" + httpPort); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

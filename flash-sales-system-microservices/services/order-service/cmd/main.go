package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flash-sales-system-microservices/pkg/logger"
	"flash-sales-system-microservices/pkg/natsutil"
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
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = fmt.Sprintf("nats://localhost:%s", getenv("NATS_PORT", "4222"))
	}
	httpPort := getenv("ORDER_PORT", "8083")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. PostgreSQL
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

	// 2. NATS JetStream
	nc, js, err := natsutil.Connect(natsURL, "order-service")
	if err != nil {
		log.Error("nats connect failed", "err", err)
		os.Exit(1)
	}
	defer nc.Close()

	if err := natsutil.EnsureStream(ctx, js); err != nil {
		log.Error("nats ensure stream failed", "err", err)
		os.Exit(1)
	}

	repo := order.NewPostgresRepository(pool)
	svc := order.NewService(repo, js)
	handler := order.NewHandler(svc)

	// 3. Start NATS Consumer
	consumer := order.NewConsumer(js, svc, log)
	consumeCtx, err := consumer.Start(ctx)
	if err != nil {
		log.Error("start consumer failed", "err", err)
		os.Exit(1)
	}
	defer consumeCtx.Stop()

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
		consumeCtx.Stop()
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

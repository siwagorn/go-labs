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
	"flash-sales-system-microservices/services/stock-service/internal/stock"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	log := logger.New("stock-service")

	_ = godotenv.Load("../../.env")

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = fmt.Sprintf("localhost:%s", getenv("REDIS_PORT", "6379"))
	}
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = fmt.Sprintf("nats://localhost:%s", getenv("NATS_PORT", "4222"))
	}
	httpPort := getenv("STOCK_PORT", "8082")

	// 1. Redis
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer func() { _ = rdb.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Error("redis ping failed", "err", err)
		os.Exit(1)
	}

	// 2. NATS JetStream
	nc, js, err := natsutil.Connect(natsURL, "stock-service")
	if err != nil {
		log.Error("nats connect failed", "err", err)
		os.Exit(1)
	}
	defer nc.Close()

	if err := natsutil.EnsureStream(ctx, js); err != nil {
		log.Error("nats ensure stream failed", "err", err)
		os.Exit(1)
	}

	repo := stock.NewRedisRepository(rdb)
	svc := stock.NewService(repo)
	handler := stock.NewHandler(svc)

	// 3. Start NATS Consumer
	consumer := stock.NewConsumer(js, svc, log)
	consumeCtx, err := consumer.Start(ctx)
	if err != nil {
		log.Error("start consumer failed", "err", err)
		os.Exit(1)
	}
	defer consumeCtx.Stop()

	app := fiber.New()
	app.Use(recover.New())
	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "stock-service"})
	})

	api := app.Group("/api/v1")
	handler.RegisterRoutes(api)

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Info("shutting down stock-service")
		consumeCtx.Stop()
		_ = app.ShutdownWithTimeout(5 * time.Second)
	}()

	log.Info("stock-service listening", "port", httpPort)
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

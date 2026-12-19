package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flash-sales-system-microservices/pkg/logger"
	"flash-sales-system-microservices/services/catalog-service/internal/product"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func main() {
	log := logger.New("catalog-service")

	// โหลด .env จาก root folder (ถ้ามี)
	_ = godotenv.Load("../../.env")

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		user := getenv("MONGO_USER", "admin")
		pass := getenv("MONGO_PASSWORD", "secretpass")
		port := getenv("MONGO_PORT", "27017")
		mongoURI = fmt.Sprintf("mongodb://%s:%s@localhost:%s/?authSource=admin", user, pass, port)
	}
	dbName := getenv("MONGO_DB", "catalog_db")
	httpPort := getenv("CATALOG_PORT", "8081")

	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Error("mongo connect failed", "err", err)
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Error("mongo ping failed", "err", err)
		os.Exit(1)
	}

	repo := product.NewMongoRepository(client.Database(dbName))
	if err := repo.EnsureIndexes(ctx); err != nil {
		log.Error("ensure indexes failed", "err", err)
		os.Exit(1)
	}

	svc := product.NewService(repo)
	handler := product.NewHandler(svc)

	app := fiber.New()
	app.Use(recover.New())

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "catalog-service"})
	})

	api := app.Group("/api/v1")
	handler.RegisterRoutes(api)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Info("shutting down catalog-service")
		_ = app.ShutdownWithTimeout(5 * time.Second)
	}()

	log.Info("catalog-service listening", "port", httpPort)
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

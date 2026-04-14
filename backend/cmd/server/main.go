package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/agrowater/backend/internal/config"
	"github.com/agrowater/backend/internal/database"
	"github.com/agrowater/backend/internal/handlers"
	"github.com/agrowater/backend/internal/middleware"
	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config validation failed: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	if err := database.SeedData(db); err != nil {
		log.Fatalf("failed to seed data: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName:               "Agrowater API",
		ServerHeader:          "Agrowater",
		DisableStartupMessage: false,
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           120 * time.Second,
		BodyLimit:             32 * 1024 * 1024, // 32 MB max request body
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(recover.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.RequestID())
	app.Use(middleware.StructuredLogger())
	app.Use(middleware.Prometheus())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
	}))

	api := app.Group("/api/v1")

	api.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	api.Use(middleware.RateLimit(100, 200))

	auth := api.Group("/auth")
	auth.Use(middleware.AuthRateLimit(5, 10))

	mw := middleware.NewMiddleware(cfg)

	handlers.Register(api, auth, db, cfg, mw)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")
}

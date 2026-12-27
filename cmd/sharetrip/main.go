package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	config "job4j.ru/share_trip/configs"
	"job4j.ru/share_trip/internal/api"
	"job4j.ru/share_trip/internal/app"
	"job4j.ru/share_trip/internal/db"
	"job4j.ru/share_trip/internal/middleware"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/observability/tracing"
	"job4j.ru/share_trip/internal/repository"
)

func main() {
	ctx := context.Background()

	// Logger
	logger, logFile, err := app.NewLogger()
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := logFile.Close(); err != nil {
			log.Printf("error closing log file: %v", err)
		}
	}()

	// OpenTelemetry
	tp, err := tracing.NewProvider(ctx, tracing.Config{
		ServiceName:    "share-trip",
		ServiceVersion: "1.0.0",
		Environment:    "local",
		Endpoint:       "localhost:4319",
	})
	if err != nil {
		logger.Error("init tracing failed", "error", err)
		os.Exit(1)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown tracing failed", "error", err)
		}
	}()

	// Prometheus
	registry := prometheus.NewRegistry()
	m := metrics.New(registry)

	// Keycloak
	keycloakClientID := config.Env("KEYCLOAK_CLIENT_ID", "sharetrip-api")

	//DB
	cfg := db.Config{
		Host:     config.Env("DB_HOST", "localhost"),
		Port:     config.EnvInt("DB_PORT", 6543),
		User:     config.Env("DB_USER", "postgres"),
		Password: config.Env("DB_PASSWORD", "password"),
		DBName:   config.Env("DB_NAME", "sharetrip"),
		SSLMode:  config.Env("DB_SSLMODE", "disable"),
	}

	pool, err := db.NewPool(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	repo := repository.NewRepoPg(pool, m)

	//Server
	server := api.NewServer(repo, pool, registry, m, keycloakClientID)

	app := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
	})
	app.Use(tracing.NewFiberMiddleware())
	app.Use(middleware.Correlation(logger))
	app.Use(api.NewHTTPMetricsMiddleware(m))
	app.Use(middleware.KeycloakRefreshTokenMiddleware(
		middleware.KeycloakConfig{
			Issuer:       config.Env("KEYCLOAK_ISSUER", "http://localhost:8087/realms/sharetrip"),
			ClientID:     keycloakClientID,
			ClientSecret: config.Env("KEYCLOAK_CLIENT_SECRET", "uBf11le5WtAlLKa68RML8ye5m1nhEBMy"),
		},
	))

	server.Route(app.Group("/api"))

	// /metrics endpoint (outside /api group)
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.HandlerFor(registry, promhttp.HandlerOpts{})))

	port := config.EnvInt("APP_PORT", 8080)
	addr := fmt.Sprintf(":%d", port)
	err = app.Listen(addr)
	if err != nil {
		log.Fatal(err)
	}
}

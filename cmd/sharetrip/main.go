package main

import (
	"context"
	"fmt"
	"log"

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
	"job4j.ru/share_trip/internal/repository"
)

func main() {
	ctx := context.Background()

	logger, logFile, err := app.NewLogger()
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := logFile.Close(); err != nil {
			log.Printf("error closing log file: %v", err)
		}
	}()

	// Prometheus
	registry := prometheus.NewRegistry()
	m := metrics.New(registry)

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
	server := api.NewServer(repo, pool, registry, m)

	app := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
	})
	app.Use(middleware.Correlation(logger))
	app.Use(api.NewHTTPMetricsMiddleware(m))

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

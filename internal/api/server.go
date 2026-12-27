package api

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"job4j.ru/share_trip/internal/domain"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/repository"
	"job4j.ru/share_trip/internal/service"
)

type Server struct {
	Repository       *repository.RepoPg
	Service          *service.Service
	registry         *prometheus.Registry
	keycloakClientID string
}

func NewServer(repo *repository.RepoPg, pool *pgxpool.Pool, registry *prometheus.Registry, m *metrics.Metrics, keycloakClientID string) *Server {
	dom := &domain.Domain{
		Repository: repo,
	}
	svc := &service.Service{
		Domain:     dom,
		Repository: repo,
		Pool:       pool,
		Metrics:    m,
	}
	return &Server{
		Repository:       repo,
		Service:          svc,
		registry:         registry,
		keycloakClientID: keycloakClientID,
	}
}

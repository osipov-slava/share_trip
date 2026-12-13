package service

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"job4j.ru/share_trip/internal/domain"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/repository"
)

type Service struct {
	Domain     *domain.Domain
	Repository *repository.RepoPg
	Metrics    *metrics.Metrics
	Pool       *pgxpool.Pool
}

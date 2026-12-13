package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"job4j.ru/share_trip/internal/observability/metrics"
)

type RepoPg struct {
	pool    *pgxpool.Pool
	metrics *metrics.Metrics
}

func NewRepoPg(pool *pgxpool.Pool, metrics *metrics.Metrics) *RepoPg {
	return &RepoPg{
		pool:    pool,
		metrics: metrics,
	}
}

// Ping проверяет соединение с БД
func (r *RepoPg) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

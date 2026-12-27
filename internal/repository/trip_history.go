package repository

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/observability/metrics"
)

type TripHistory struct {
	ID         uuid.UUID
	TripID     uuid.UUID
	FromStatus *string
	ToStatus   string
	CreatedAt  time.Time
}

func (r *RepoPg) CreateTripHistory(
	ctx context.Context,
	tx pgx.Tx,
	tripHistory TripHistory,
) error {
	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"trip_history_create",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"trip_history_create",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var created TripHistory
	err := tx.QueryRow(
		ctx,
		`INSERT INTO trip_history (id, trip_id, from_status, to_status, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, trip_id, from_status, to_status, created_at`,
		tripHistory.ID,
		tripHistory.TripID,
		tripHistory.FromStatus,
		tripHistory.ToStatus,
		tripHistory.CreatedAt,
	).Scan(
		&created.ID,
		&created.TripID,
		&created.FromStatus,
		&created.ToStatus,
		&created.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrCreateFailed)
		log.Debug("db error", "err", err, "op", "CreateTripHistory")
		return apperr.ErrCreateFailed
	}
	result = metrics.Success
	return nil
}

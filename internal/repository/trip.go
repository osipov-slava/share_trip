package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/observability/logctx"
	"job4j.ru/share_trip/internal/observability/metrics"
)

type Trip struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	FromPoint      string
	ToPoint        string
	DepartureTime  time.Time
	AvailableSeats int
	Status         string
	CreatedAt      time.Time
}

func (r *RepoPg) GetTrip(ctx context.Context, id uuid.UUID) (*Trip, error) {
	tracer := otel.Tracer("TripRepository")
	ctx, span := tracer.Start(ctx, "TripRepository.GetByID")
	defer span.End()

	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"trip_get",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"trip_get",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var trip Trip
	err := r.pool.QueryRow(
		ctx,
		`SELECT id, client_id, from_point, to_point, departure_time, seats, status, created_at
		 FROM trips WHERE id = $1`,
		id,
	).Scan(
		&trip.ID,
		&trip.ClientID,
		&trip.FromPoint,
		&trip.ToPoint,
		&trip.DepartureTime,
		&trip.AvailableSeats,
		&trip.Status,
		&trip.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrNotFound)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("trip %d not found: %w", id, apperr.ErrNotFound)
		}
		return nil, fmt.Errorf("querying trip %d: %w", id, err)
	}
	result = "success"
	return &trip, nil
}

func (r *RepoPg) CreateTrip(
	ctx context.Context,
	tx pgx.Tx,
	trip Trip,
) (*Trip, error) {
	logger := logctx.Logger(ctx).With(
		slog.String("layer", "repository"),
		slog.String("repository", "TripRepository"),
		slog.String("operation", "Create"),
		slog.String("trip_id", trip.ID.String()),
		slog.String("client_id", trip.ClientID.String()),
	)
	logger.Info("insert trip started")

	tracer := otel.Tracer("TripRepository")
	ctx, span := tracer.Start(ctx, "TripRepository.CreateTrip")
	defer span.End()

	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"trip_create",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"trip_create",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var created Trip
	err := tx.QueryRow(
		ctx,
		`INSERT INTO trips (id, client_id, from_point, to_point, departure_time, seats, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, client_id, from_point, to_point, departure_time, seats, status, created_at`,
		trip.ID,
		trip.ClientID,
		trip.FromPoint,
		trip.ToPoint,
		trip.DepartureTime,
		trip.AvailableSeats,
		trip.Status,
		trip.CreatedAt,
	).Scan(
		&created.ID,
		&created.ClientID,
		&created.FromPoint,
		&created.ToPoint,
		&created.DepartureTime,
		&created.AvailableSeats,
		&created.Status,
		&created.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrCreateFailed)
		logger.Error(
			"insert trip failed",
			slog.Any("error", err),
		)
		return nil, apperr.ErrCreateFailed
	}

	span.SetAttributes(
		attribute.String("created_trip_id", created.ID.String()),
	)

	result = "success"
	logger.Info("insert trip completed")
	return &created, nil
}

func (r *RepoPg) GetForUpdateByID(
	ctx context.Context,
	tx pgx.Tx,
	id uuid.UUID,
) (*Trip, error) {
	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"trip_get_for_update",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"trip_get_for_update",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var trip Trip
	err := tx.QueryRow(
		ctx,
		`SELECT id, client_id, from_point, to_point, departure_time, seats, status, created_at
        		 FROM trips WHERE id = $1
        		 FOR UPDATE`,
		id,
	).Scan(
		&trip.ID,
		&trip.ClientID,
		&trip.FromPoint,
		&trip.ToPoint,
		&trip.DepartureTime,
		&trip.AvailableSeats,
		&trip.Status,
		&trip.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrNotFound)
		log.Debug("db error", "err", err, "op", "GetForUpdateByID")
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("trip %d not found: %w", id, apperr.ErrNotFound)
		}
		return nil, apperr.ErrUpdateFailed
	}
	result = "success"
	return &trip, nil
}

func (r *RepoPg) Update(
	ctx context.Context,
	tx pgx.Tx,
	trip Trip,
) (*Trip, error) {
	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"trip_update",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"trip_update",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var updatedTrip Trip
	err := tx.QueryRow(
		ctx,
		`UPDATE trips
		 SET status = $2
		 WHERE id = $1
		 RETURNING id, client_id, from_point, to_point, departure_time, seats, status, created_at`,
		trip.ID,
		trip.Status,
	).Scan(
		&updatedTrip.ID,
		&updatedTrip.ClientID,
		&updatedTrip.FromPoint,
		&updatedTrip.ToPoint,
		&updatedTrip.DepartureTime,
		&updatedTrip.AvailableSeats,
		&updatedTrip.Status,
		&updatedTrip.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrUpdateFailed)
		log.Debug("db error", "err", err, "op", "Update")
		return nil, apperr.ErrUpdateFailed
	}
	result = metrics.Success
	return &updatedTrip, nil
}

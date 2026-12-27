package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/domain"
	"job4j.ru/share_trip/internal/observability/logctx"
	"job4j.ru/share_trip/internal/observability/metrics"
)

type CreateTripRequest struct {
	ClientID       uuid.UUID
	FromPoint      string
	ToPoint        string
	DepartureTime  time.Time
	AvailableSeats int
}

type CreateTripResponse struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	FromPoint      string
	ToPoint        string
	DepartureTime  time.Time
	AvailableSeats int
	Status         string
	CreatedAt      time.Time
}

func (s *Service) CreateTrip(
	ctx context.Context,
	request CreateTripRequest,
) (CreateTripResponse, error) {
	logger := logctx.Logger(ctx).With(
		slog.String("service", "TripService"),
		slog.String("operation", "CreateTrip"),
		slog.String("client_id", request.ClientID.String()),
	)
	logger.Info("create trip started")

	ctx, span := otel.Tracer("TripService").Start(ctx, "TripService.CreateTrip")
	defer span.End()

	started := time.Now()
	var result string
	defer func() {
		s.Metrics.TripCreateTotal.WithLabelValues(result).Inc()
		s.Metrics.TripCreateDuration.WithLabelValues(result).
			Observe(time.Since(started).Seconds())
	}()

	response, err := tx(ctx, s.Pool, func(tx pgx.Tx) (*CreateTripResponse, error) {
		txLogger := logger.With(
			slog.String("layer", "transaction"),
		)
		txLogger.Info("transaction started")

		resp, err := s.Domain.CreateTrip(ctx, tx, domain.CreateTripRequest(request))
		if err != nil {
			txLogger.Error(
				"create trip usecase failed",
				slog.Any("error", err),
			)
			return nil, err
		}

		txLogger.Info(
			"transaction completed",
			slog.String("trip_id", resp.ID.String()),
		)

		return &CreateTripResponse{
			ID:             resp.ID,
			ClientID:       resp.ClientID,
			FromPoint:      resp.FromPoint,
			ToPoint:        resp.ToPoint,
			DepartureTime:  resp.DepartureTime,
			AvailableSeats: resp.AvailableSeats,
			Status:         resp.Status,
			CreatedAt:      resp.CreatedAt,
		}, nil
	})

	if err != nil {
		result = apperr.GetErrGroup(err)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		logger.Error(
			"create trip failed",
			slog.Any("error", err),
		)
		return CreateTripResponse{}, fmt.Errorf("failed in transaction: %w", err)
	}

	result = metrics.Success
	logger.Info(
		"create trip completed",
		slog.String("trip_id", response.ID.String()),
	)
	return CreateTripResponse(*response), nil
}

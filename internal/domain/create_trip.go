package domain

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/observability/logctx"
	"job4j.ru/share_trip/internal/repository"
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

func (d Domain) CreateTrip(
	ctx context.Context,
	tx pgx.Tx,
	req CreateTripRequest,
) (CreateTripResponse, error) {
	logger := logctx.Logger(ctx).With(
		slog.String("layer", "usecase"),
		slog.String("usecase", "TripUsecase.CreateTrip"),
		slog.String("client_id", req.ClientID.String()),
	)
	logger.Info("create trip usecase started")

	tracer := otel.Tracer("TripUsecase")
	ctx, span := tracer.Start(ctx, "TripUsecase.CreateTrip")
	defer span.End()

	if req.AvailableSeats < 1 {
		logger.Error(
			fmt.Sprintf("invalid parameters: available seats: (%d)", req.AvailableSeats),
			slog.Any("error", apperr.ErrInvalidAvailableSeats),
		)
		return CreateTripResponse{}, fmt.Errorf("available seats: (%d): %w", req.AvailableSeats, apperr.ErrInvalidAvailableSeats)
	}
	if req.DepartureTime.Before(time.Now()) {
		logger.Error(
			fmt.Sprintf("invalid parameters: departure time: (%s)", req.DepartureTime),
			slog.Any("error", apperr.ErrInvalidDepartureTime),
		)
		return CreateTripResponse{}, fmt.Errorf("departure time: (%s): %w", req.DepartureTime, apperr.ErrInvalidDepartureTime)
	}
	if req.FromPoint == req.ToPoint {
		logger.Error(
			fmt.Sprintf("invalid parameters: from point: (%s), to point: (%s)", req.FromPoint, req.ToPoint),
			slog.Any("error", apperr.ErrInvalidPoints),
		)
		return CreateTripResponse{}, fmt.Errorf("from point: (%s), to point: (%s): %w", req.FromPoint, req.ToPoint, apperr.ErrInvalidPoints)
	}
	if req.ClientID == uuid.Nil {
		logger.Error(
			fmt.Sprintf("invalid parameters: client id: (%s)", req.ClientID),
			slog.Any("error", apperr.ErrInvalidClientID),
		)
		return CreateTripResponse{}, fmt.Errorf("client id: (%s): %w", req.ClientID, apperr.ErrInvalidClientID)
	}

	tripID := uuid.New()
	trip := repository.Trip{
		ID:             tripID,
		ClientID:       req.ClientID,
		FromPoint:      req.FromPoint,
		ToPoint:        req.ToPoint,
		DepartureTime:  req.DepartureTime,
		AvailableSeats: req.AvailableSeats,
		Status:         TripStatusDraft,
		CreatedAt:      time.Now(),
	}

	createdTrip, err := d.Repository.CreateTrip(ctx, tx, trip)
	if err != nil {
		logger.Error(
			"repository create trip failed",
			slog.Any("error", err),
		)
		return CreateTripResponse{}, fmt.Errorf("failed create Trip, %w", err)
	}

	tripHistoryID := uuid.New()
	tripHistory := repository.TripHistory{
		ID:         tripHistoryID,
		TripID:     tripID,
		FromStatus: nil,
		ToStatus:   TripStatusDraft,
		CreatedAt:  time.Now(),
	}

	err = d.Repository.CreateTripHistory(ctx, tx, tripHistory)
	if err != nil {
		logger.Info(
			"repository create tripHistory failed",
			slog.Any("error", err),
		)
		return CreateTripResponse{}, fmt.Errorf("failed create TripHistory, %w", err)
	}

	logger.Info(
		"create trip usecase completed",
		slog.String("trip_id", trip.ID.String()),
	)

	return CreateTripResponse{
		ID:             createdTrip.ID,
		ClientID:       createdTrip.ClientID,
		FromPoint:      createdTrip.FromPoint,
		ToPoint:        createdTrip.ToPoint,
		DepartureTime:  createdTrip.DepartureTime,
		AvailableSeats: createdTrip.AvailableSeats,
		Status:         createdTrip.Status,
		CreatedAt:      createdTrip.CreatedAt,
	}, nil
}

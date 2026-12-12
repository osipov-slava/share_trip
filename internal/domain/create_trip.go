package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"job4j.ru/share_trip/internal/apperr"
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
	if req.AvailableSeats < 1 {
		return CreateTripResponse{}, fmt.Errorf("available seats: (%d): %w", req.AvailableSeats, apperr.ErrInvalidAvailableSeats)
	}
	if req.DepartureTime.Before(time.Now()) {
		return CreateTripResponse{}, fmt.Errorf("departure time: (%s): %w", req.DepartureTime, apperr.ErrInvalidDepartureTime)
	}
	if req.FromPoint == req.ToPoint {
		return CreateTripResponse{}, fmt.Errorf("from point: (%s), to point: (%s): %w", req.FromPoint, req.ToPoint, apperr.ErrInvalidPoints)
	}
	if req.ClientID == uuid.Nil {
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
		return CreateTripResponse{}, fmt.Errorf("failed create TripHistory, %w", err)
	}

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

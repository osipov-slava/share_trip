package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

type GetTripRequest struct {
	TripID uuid.UUID
}

type GetTripResponse struct {
	ID             uuid.UUID
	ClientID       uuid.UUID
	FromPoint      string
	ToPoint        string
	DepartureTime  time.Time
	AvailableSeats int
	Status         string
	CreatedAt      time.Time
}

func (d Domain) GetTrip(
	ctx context.Context,
	req GetTripRequest,
) (GetTripResponse, error) {
	tracer := otel.Tracer("TripUsecase")
	ctx, span := tracer.Start(ctx, "TripUsecase.GetTrip")
	defer span.End()

	trip, err := d.Repository.GetTrip(ctx, req.TripID)
	if err != nil {
		return GetTripResponse{}, err
	}

	return GetTripResponse{
		ID:             trip.ID,
		ClientID:       trip.ClientID,
		FromPoint:      trip.FromPoint,
		ToPoint:        trip.ToPoint,
		DepartureTime:  trip.DepartureTime,
		AvailableSeats: trip.AvailableSeats,
		Status:         trip.Status,
		CreatedAt:      trip.CreatedAt,
	}, nil
}

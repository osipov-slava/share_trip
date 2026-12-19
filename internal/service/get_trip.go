package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/domain"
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

func (s *Service) GetTrip(
	ctx context.Context,
	request GetTripRequest,
) (GetTripResponse, error) {
	ctx, span := otel.Tracer("TripService").Start(ctx, "TripService.GetTrip")
	defer span.End()

	trip, err := s.Domain.GetTrip(ctx, domain.GetTripRequest(request))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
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

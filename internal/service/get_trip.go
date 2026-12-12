package service

import (
	"context"
	"time"

	"github.com/google/uuid"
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
	trip, err := s.Domain.GetTrip(ctx, domain.GetTripRequest(request))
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

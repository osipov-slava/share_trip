package api

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/service"
)

type GetTripRequest struct {
	TripID uuid.UUID `json:"id"`
}

type GetTripResponse struct {
	ID             uuid.UUID `json:"id"`
	ClientID       uuid.UUID `json:"client_id"`
	FromPoint      string    `json:"from_point"`
	ToPoint        string    `json:"to_point"`
	DepartureTime  time.Time `json:"departure_time"`
	AvailableSeats int       `json:"available_seats"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

func (s *Server) GetTrip(c *fiber.Ctx) error {
	tracer := otel.Tracer("trip-api")
	ctx, span := tracer.Start(c.UserContext(), "GetTripHandler")
	defer span.End()
	c.Set("trace-id", span.SpanContext().TraceID().String())

	tripID := c.Query("id")
	if tripID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "id is required")
	}
	tripUUID, err := uuid.Parse(tripID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	span.SetAttributes(
		attribute.String("trip_id", tripID),
	)

	res, err := s.Service.GetTrip(ctx,
		service.GetTripRequest{
			TripID: tripUUID,
		})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Errorw("usecase.GetTrip", err)
		switch {
		//404
		case errors.Is(err, apperr.ErrNotFound):
			return fiber.NewError(fiber.StatusNotFound, apperr.ErrNotFound.Error())
		//500
		default:
			return fiber.NewError(fiber.StatusInternalServerError, "Something wrong")
		}
	}

	return c.Status(fiber.StatusOK).JSON(GetTripResponse{
		ID:             res.ID,
		ClientID:       res.ClientID,
		FromPoint:      res.FromPoint,
		ToPoint:        res.ToPoint,
		DepartureTime:  res.DepartureTime,
		AvailableSeats: res.AvailableSeats,
		Status:         res.Status,
		CreatedAt:      res.CreatedAt,
	})
}

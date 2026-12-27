package api

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/middleware"
	"job4j.ru/share_trip/internal/observability/logctx"
	"job4j.ru/share_trip/internal/service"
)

type CreateTripRequest struct {
	FromPoint      string    `json:"from_point"`
	ToPoint        string    `json:"to_point"`
	DepartureTime  time.Time `json:"departure_time"`
	AvailableSeats int       `json:"available_seats"`
}

type CreateTripResponse struct {
	ID             uuid.UUID `json:"id"`
	ClientID       uuid.UUID `json:"client_id"`
	FromPoint      string    `json:"from_point"`
	ToPoint        string    `json:"to_point"`
	DepartureTime  time.Time `json:"departure_time"`
	AvailableSeats int       `json:"available_seats"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

func (s *Server) CreateTrip(c *fiber.Ctx) error {
	ctx := c.UserContext()

	logger := logctx.Logger(ctx).With(
		slog.String("server", "TripServer"),
		slog.String("handler", "CreateTrip"),
	)

	tracer := otel.Tracer("trip-api")
	ctx, span := tracer.Start(c.UserContext(), "CreateTripHandler")
	defer span.End()
	c.Set("trace-id", span.SpanContext().TraceID().String())

	// Получить ИД клиента из Claim
	claims, err := middleware.ClaimsFromContext(c)
	if err != nil {
		return err
	}
	clientID := uuid.MustParse(claims.Subject)

	// Остальные данные из POST body
	var req CreateTripRequest
	if err := c.BodyParser(&req); err != nil {
		logger.Warn(
			"create trip failed: invalid json body",
			slog.Any("error", err),
		)
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	// Валидация
	if clientID.String() == "" {
		logger.Warn("create trip failed: client_id is required is required")
		return fiber.NewError(fiber.StatusBadRequest, "from_point is required")
	}
	if req.FromPoint == "" {
		logger.Warn("create trip failed: from_point is required")
		return fiber.NewError(fiber.StatusBadRequest, "from_point is required")
	}
	if req.ToPoint == "" {
		logger.Warn("create trip failed: to_point is required")
		return fiber.NewError(fiber.StatusBadRequest, "to_point is required")
	}

	span.SetAttributes(
		attribute.String("client_id", clientID.String()),
	)

	logger = logger.With(
		slog.String("client_id", clientID.String()),
	)
	ctx = logctx.WithLogger(ctx, logger)
	logger.Info("create trip request accepted")

	res, err := s.Service.CreateTrip(ctx,
		service.CreateTripRequest{
			ClientID:       clientID,
			FromPoint:      req.FromPoint,
			ToPoint:        req.ToPoint,
			DepartureTime:  req.DepartureTime,
			AvailableSeats: req.AvailableSeats,
		})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		logger.Error(
			"create trip failed",
			slog.Any("error", err),
		)
		switch {
		// 400
		case errors.Is(err, apperr.ErrInvalidAvailableSeats):
			return fiber.NewError(fiber.StatusBadRequest, apperr.ErrInvalidAvailableSeats.Error())
		case errors.Is(err, apperr.ErrInvalidDepartureTime):
			return fiber.NewError(fiber.StatusBadRequest, apperr.ErrInvalidDepartureTime.Error())
		case errors.Is(err, apperr.ErrInvalidPoints):
			return fiber.NewError(fiber.StatusBadRequest, apperr.ErrInvalidPoints.Error())
		case errors.Is(err, apperr.ErrInvalidClientID):
			return fiber.NewError(fiber.StatusBadRequest, apperr.ErrInvalidClientID.Error())
		//500
		default:
			return fiber.NewError(fiber.StatusInternalServerError, "Something wrong")
		}
	}

	span.SetAttributes(
		attribute.String("trip_id", res.ID.String()),
	)
	logger.Info(
		"create trip completed",
		slog.String("trip_id", res.ID.String()),
	)
	return c.Status(fiber.StatusCreated).JSON(CreateTripResponse(res))
}

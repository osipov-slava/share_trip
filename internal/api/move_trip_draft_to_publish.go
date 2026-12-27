package api

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/middleware"
	"job4j.ru/share_trip/internal/service"
)

type MoveTripDraftToPublishRequest struct {
	ID uuid.UUID `json:"id"`
}

type MoveTripDraftToPublishResponse struct {
	ID uuid.UUID `json:"id"`
}

func (s *Server) MoveTripDraftToPublish(c *fiber.Ctx) error {
	tracer := otel.Tracer("trip-api")
	ctx, span := tracer.Start(c.UserContext(), "PublishTripHandler")
	defer span.End()
	c.Set("trace-id", span.SpanContext().TraceID().String())

	// Получить ИД клиента из Claim
	claims, err := middleware.ClaimsFromContext(c)
	if err != nil {
		return err
	}
	clientID := uuid.MustParse(claims.Subject)

	var req MoveTripDraftToPublishRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	span.SetAttributes(
		attribute.String("trip_id", req.ID.String()),
		attribute.String("client_id", clientID.String()),
	)

	res, err := s.Service.MoveTripDraftToPublish(ctx,
		service.MoveTripDraftToPublishModelRequest{
			ID:       req.ID,
			ClientID: clientID,
		})

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		log.Errorw("usecase.MoveTripDraftToPublish", err)
		switch {
		//204
		case errors.Is(err, apperr.ErrDuplicateAction):
			return fiber.NewError(fiber.StatusNoContent, apperr.ErrDuplicateAction.Error())
		//403
		case errors.Is(err, apperr.ErrForbiddenClientId):
			return fiber.NewError(fiber.StatusForbidden, apperr.ErrForbiddenClientId.Error())
		//404
		case errors.Is(err, apperr.ErrNotFound):
			return fiber.NewError(fiber.StatusNotFound, apperr.ErrNotFound.Error())
		//409
		case errors.Is(err, apperr.ErrTransitionStatus):
			return fiber.NewError(fiber.StatusConflict, apperr.ErrTransitionStatus.Error())
		//500
		default:
			return fiber.NewError(fiber.StatusInternalServerError, "Something wrong")
		}
	}

	return c.Status(fiber.StatusCreated).JSON(MoveTripDraftToPublishResponse(res))
}

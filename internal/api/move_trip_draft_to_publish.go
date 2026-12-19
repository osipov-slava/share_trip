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
	"job4j.ru/share_trip/internal/service"
)

type MoveTripDraftToPublishRequest struct {
	ID       uuid.UUID `json:"id"`
	ClientID uuid.UUID `json:"client_id"`
}

type MoveTripDraftToPublishResponse struct {
	ID uuid.UUID `json:"id"`
}

func (s *Server) MoveTripDraftToPublish(c *fiber.Ctx) error {
	tracer := otel.Tracer("trip-api")
	ctx, span := tracer.Start(c.UserContext(), "PublishTripHandler")
	defer span.End()
	c.Set("trace-id", span.SpanContext().TraceID().String())

	var req MoveTripDraftToPublishRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	span.SetAttributes(
		attribute.String("trip_id", req.ID.String()),
		attribute.String("client_id", req.ClientID.String()),
	)

	res, err := s.Service.MoveTripDraftToPublish(ctx,
		service.MoveTripDraftToPublishModelRequest(req))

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

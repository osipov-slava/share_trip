package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/repository"
)

type MoveTripDraftToPublishRequest struct {
	ID       uuid.UUID
	ClientID uuid.UUID
}

type MoveTripDraftToPublishResponse struct {
	ID uuid.UUID
}

func (d Domain) MoveTripDraftToPublish(
	ctx context.Context,
	tx pgx.Tx,
	req MoveTripDraftToPublishRequest,
) (MoveTripDraftToPublishResponse, uuid.UUID, error) {
	tracer := otel.Tracer("TripUsecase")
	ctx, span := tracer.Start(ctx, "TripUsecase.PublishTrip")
	defer span.End()

	trip, err := d.Repository.GetForUpdateByID(ctx, tx, req.ID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishResponse{}, uuid.Nil, err
	}

	if trip.ClientID != req.ClientID {
		err := fmt.Errorf("client %s is not driver of trip %s : %w", req.ClientID, req.ID, apperr.ErrForbiddenClientId)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishResponse{}, uuid.Nil, err
	}

	if trip.Status == TripStatusPublished {
		err := fmt.Errorf("trip %s already chosen status : %w", req.ID, apperr.ErrDuplicateAction)
		span.RecordError(err)
		return MoveTripDraftToPublishResponse{
			ID: trip.ID,
		}, uuid.Nil, err
	}

	if trip.Status != TripStatusDraft {
		err := fmt.Errorf("invalid trip status: expected %s, got %s : %w", TripStatusDraft, trip.Status, apperr.ErrTransitionStatus)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishResponse{}, uuid.Nil, err
	}
	draftStatus := string(trip.Status) // memo previous value
	trip.Status = TripStatusPublished

	updatedTrip, err := d.Repository.Update(ctx, tx, *trip)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishResponse{}, uuid.Nil, err
	}

	tripHistoryID := uuid.New()
	tripHistory := repository.TripHistory{
		ID:         tripHistoryID,
		TripID:     req.ID,
		FromStatus: &draftStatus,
		ToStatus:   TripStatusPublished,
		CreatedAt:  time.Now(),
	}

	err = d.Repository.CreateTripHistory(ctx, tx, tripHistory)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishResponse{}, uuid.Nil, fmt.Errorf("failed create TripHistory, %w", err)
	}

	span.SetAttributes(
		attribute.String("new_status", updatedTrip.Status),
	)

	return MoveTripDraftToPublishResponse{
		ID: updatedTrip.ID,
	}, tripHistoryID, nil
}

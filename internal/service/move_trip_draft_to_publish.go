package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/domain"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/repository"
)

type MoveTripDraftToPublishModelRequest struct {
	ID       uuid.UUID
	ClientID uuid.UUID
}

type MoveTripDraftToPublishModelResponse struct {
	ID uuid.UUID
}

func (s *Service) MoveTripDraftToPublish(
	ctx context.Context,
	request MoveTripDraftToPublishModelRequest,
) (MoveTripDraftToPublishModelResponse, error) {
	ctx, span := otel.Tracer("TripService").Start(ctx, "TripService.PublishTrip")
	defer span.End()

	started := time.Now()
	var result string
	defer func() {
		s.Metrics.TripPublishTotal.WithLabelValues(result).Inc()
		s.Metrics.TripPublishDuration.WithLabelValues(result).
			Observe(time.Since(started).Seconds())
	}()

	response, err := tx(ctx, s.Pool, func(tx pgx.Tx) (*MoveTripDraftToPublishModelResponse, error) {
		resp, tripHistoryID, err := s.Domain.MoveTripDraftToPublish(ctx, tx, domain.MoveTripDraftToPublishRequest(request))
		if err != nil {
			return nil, err
		}

		// transaction outbox
		payload, err := json.Marshal(map[string]string{
			"task": resp.ID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("domain.MoveTripDraftToPublish json.Marshal: %w", err)
		}

		outboxEvent := repository.OutboxEvent{
			ID:          tripHistoryID,
			EventName:   "trip_published",
			AggregateID: resp.ID,
			Payload:     string(payload), // `{"task":"..."}`
			CreatedAt:   time.Now(),
		}

		err = s.Repository.CreateOutboxEvent(ctx, tx, outboxEvent)
		if err != nil {
			return nil, fmt.Errorf("failed create OutboxEvent, %w", err)
		}
		// end transaction outbox

		return &MoveTripDraftToPublishModelResponse{
			ID: resp.ID,
		}, nil
	})

	if err != nil {
		result = apperr.GetErrGroup(err)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return MoveTripDraftToPublishModelResponse{}, fmt.Errorf("failed in transaction: %w", err)
	}

	result = metrics.Success
	return MoveTripDraftToPublishModelResponse{
		ID: response.ID,
	}, nil
}

package repository

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"job4j.ru/share_trip/internal/apperr"
	"job4j.ru/share_trip/internal/observability/metrics"
)

type OutboxEvent struct {
	ID          uuid.UUID
	EventName   string
	AggregateID uuid.UUID
	Payload     string
	CreatedAt   time.Time
}

func (r *RepoPg) CreateOutboxEvent(
	ctx context.Context,
	tx pgx.Tx,
	outboxEvent OutboxEvent,
) error {
	started := time.Now()
	var result string
	defer func() {
		r.metrics.RepositoryQueryTotal.WithLabelValues(
			"outbox_event_create",
			result,
		).Inc()
		r.metrics.RepositoryQueryDuration.WithLabelValues(
			"outbox_event_create",
			result,
		).Observe(time.Since(started).Seconds())
	}()

	var created OutboxEvent
	err := tx.QueryRow(
		ctx,
		`INSERT INTO outbox_event (id,event_name,aggregate_id,payload,created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id,event_name,aggregate_id,payload,created_at`,
		outboxEvent.ID,
		outboxEvent.EventName,
		outboxEvent.AggregateID,
		outboxEvent.Payload,
		outboxEvent.CreatedAt,
	).Scan(
		&created.ID,
		&created.EventName,
		&created.AggregateID,
		&created.Payload,
		&created.CreatedAt,
	)
	if err != nil {
		result = apperr.GetErrGroup(apperr.ErrCreateFailed)
		log.Debug("db error", "err", err, "op", "CreateOutboxEvent")
		return apperr.ErrCreateFailed
	}
	result = metrics.Success
	return nil
}

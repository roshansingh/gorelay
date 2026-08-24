package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/roshansingh/gorelay/internal/event"
)

func (s *Store) CreateEvent(
	ctx context.Context,
	e *event.Event,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`
		INSERT INTO events (
			id,
			webhook_id,
			payload,
			status,
			created_at
		)
		VALUES (?, ?, ?, ?, ?)
		`,
		e.ID,
		e.WebhookID,
		e.Payload,
		e.Status,
		e.CreatedAt.Unix(),
	)

	if err != nil {
		return fmt.Errorf("create event: %w", err)
	}

	return nil
}

func (s *Store) GetPendingEvents(
	ctx context.Context,
	limit int,
) ([]event.Event, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`
		SELECT
			id,
			webhook_id,
			payload,
			status,
			created_at,
			error_count
		FROM events
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT ?
		`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("get pending events: %w", err)
	}
	defer rows.Close()

	var events []event.Event

	for rows.Next() {
		var e event.Event
		var createdAt int64

		err := rows.Scan(
			&e.ID,
			&e.WebhookID,
			&e.Payload,
			&e.Status,
			&createdAt,
			&e.ErrorCount,
		)
		if err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}

		e.CreatedAt = time.Unix(createdAt, 0).UTC()

		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}

	return events, nil
}

func (s *Store) MarkEventDelivered(
	ctx context.Context,
	id string,
	deliveredAt time.Time,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`
		UPDATE events
		SET
			status = 'delivered',
			delivered_at = ?
		WHERE id = ?
		`,
		deliveredAt.Unix(),
		id,
	)

	if err != nil {
		return fmt.Errorf("mark event delivered: %w", err)
	}

	return nil
}

func (s *Store) MarkEventFailed(
	ctx context.Context,
	id string,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`
		UPDATE events
		SET
			status = 'failed',
			error_count = error_count + 1
		WHERE id = ?
		`,
		id,
	)

	if err != nil {
		return fmt.Errorf("mark event failed: %w", err)
	}

	return nil
}

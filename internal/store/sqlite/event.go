package sqlite

import (
	"context"
	"fmt"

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

package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/roshansingh/gorelay/internal/webhook"
)

func (s *Store) CreateWebhook(
	ctx context.Context,
	webhook *webhook.Webhook,
) error {
	_, err := s.db.ExecContext(
		ctx,
		`
		INSERT INTO webhooks (
			id,
			url,
			created_at
		)
		VALUES (?, ?, ?)
		`,
		webhook.ID,
		webhook.URL,
		webhook.CreatedAt.Unix(),
	)

	if err != nil {
		return fmt.Errorf("Failed to create webhook: %w", err)
	}

	return nil
}

func (s *Store) GetWebhook(
	ctx context.Context,
	id string,
) (*webhook.Webhook, error) {
	var wh webhook.Webhook
	var createdAt int64

	err := s.db.QueryRowContext(
		ctx,
		`
		SELECT id, url, created_at
		FROM webhooks
		WHERE id = ?
		`,
		id,
	).Scan(
		&wh.ID,
		&wh.URL,
		&createdAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get webhook: %w", err)
	}

	wh.CreatedAt = time.Unix(createdAt, 0).UTC()

	return &wh, nil
}

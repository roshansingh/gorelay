package sqlite

import (
	"context"
	"fmt"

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

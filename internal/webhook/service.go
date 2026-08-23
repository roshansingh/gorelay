package webhook

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) Create(ctx context.Context, url string) (*Webhook, error) {
	wh := &Webhook{
		ID:        uuid.NewString(),
		URL:       url,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.store.CreateWebhook(ctx, wh); err != nil {
		return nil, err
	}

	return wh, nil
}

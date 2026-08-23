package event

import (
	"context"
	"encoding/json"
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

func (s *Service) Create(
	ctx context.Context,
	webhookID string,
	payload json.RawMessage,
) (*Event, error) {
	event := &Event{
		ID:         uuid.NewString(),
		WebhookID:  webhookID,
		Payload:    payload,
		CreatedAt:  time.Now().UTC(),
		ErrorCount: 0,
	}

	if err := s.store.CreateEvent(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

package dispatcher

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/roshansingh/gorelay/internal/event"
	"github.com/roshansingh/gorelay/internal/webhook"
)

type Store interface {
	GetPendingEvents(ctx context.Context, limit int) ([]event.Event, error)
	GetWebhook(ctx context.Context, id string) (*webhook.Webhook, error)

	MarkEventDelivered(
		ctx context.Context,
		id string,
		deliveredAt time.Time,
	) error

	MarkEventFailed(ctx context.Context, id string) error
}

type Dispatcher struct {
	store  Store
	client *http.Client
}

func New(store Store) *Dispatcher {
	return &Dispatcher{
		store: store,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			d.dispatchPending(ctx)
		}
	}
}

func (d *Dispatcher) dispatchPending(ctx context.Context) {

	events, err := d.store.GetPendingEvents(ctx, 10)

	if err != nil {
		slog.Error("failed to load pending events", "err", err)
		return
	}

	for _, e := range events {
		if err := d.dipatch(ctx, &e); err != nil {
			slog.Error("failed to dispatch event", "err", err, "event_id", e.ID)

			if markErr := d.store.MarkEventFailed(ctx, e.ID); markErr != nil {
				slog.Error(
					"failed to mark event failed",
					"event_id", e.ID,
					"err", markErr,
				)
			}

			continue
		}

		if err := d.store.MarkEventDelivered(
			ctx,
			e.ID,
			time.Now().UTC(),
		); err != nil {
			slog.Error(
				"failed to mark event delivered",
				"event_id", e.ID,
				"err", err,
			)
		}
	}
}

func (d *Dispatcher) dipatch(ctx context.Context, e *event.Event) error {
	wh, err := d.store.GetWebhook(ctx, e.WebhookID)
	if err != nil {
		return fmt.Errorf("get webhook: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		wh.URL,
		bytes.NewReader(e.Payload),
	)

	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GoRelay-Event-ID", e.ID)

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	// Helps HTTP connection reuse.
	io.Copy(io.Discard, resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"unexpected response status: %d",
			resp.StatusCode,
		)
	}

	return nil
}

package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/roshansingh/gorelay/internal/event"
)

type CreateEventRequest struct {
	WebhookID string          `json:"webhook_id" validate:"required"`
	Payload   json.RawMessage `json:"payload" validate:"required"`
}

type CreateEventResponse struct {
	ID         string       `json:"id"`
	WebhookID  string       `json:"webhook_id"`
	Status     event.Status `json:"status"`
	ErrorCount int          `json:"error_count"`
	CreatedAt  time.Time    `json:"created_at"`
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req CreateEventRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	e, err := h.eventService.Create(
		r.Context(),
		req.WebhookID,
		req.Payload,
	)
	if err != nil {
		slog.Error("failed to create event", "err", err)

		http.Error(
			w,
			"failed to create event",
			http.StatusInternalServerError,
		)
		return
	}

	response := CreateEventResponse{
		ID:         e.ID,
		WebhookID:  e.WebhookID,
		Status:     e.Status,
		ErrorCount: e.ErrorCount,
		CreatedAt:  e.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(response)
}

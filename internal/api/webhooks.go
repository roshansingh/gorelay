package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type CreateWebhookRequest struct {
	URL string `json:"url" validate:"required,url"`
}

type CreateWebhookResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

var validate = validator.New()

func (h *Handler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	var req CreateWebhookRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	wh, err := h.webhookService.Create(
		r.Context(),
		req.URL,
	)
	if err != nil {
		slog.Error("failed to create webhook", "err", err)
		http.Error(
			w,
			"failed to create webhook",
			http.StatusInternalServerError,
		)
		return
	}

	response := CreateWebhookResponse{
		ID:  wh.ID,
		URL: wh.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(response)
}

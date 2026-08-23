package api

import (
	"github.com/roshansingh/gorelay/internal/event"
	"github.com/roshansingh/gorelay/internal/webhook"
)

type Handler struct {
	webhookService *webhook.Service
	eventService   *event.Service
}

func NewHandler(
	webhookService *webhook.Service,
	eventService *event.Service,
) *Handler {
	return &Handler{
		webhookService: webhookService,
		eventService:   eventService,
	}
}

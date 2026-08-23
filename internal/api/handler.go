package api

import "github.com/roshansingh/gorelay/internal/webhook"

type Handler struct {
	webhookService *webhook.Service
}

func NewHandler(webhookService *webhook.Service) *Handler {
	return &Handler{
		webhookService: webhookService,
	}
}

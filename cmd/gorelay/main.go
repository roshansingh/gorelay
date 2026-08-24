package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/roshansingh/gorelay/internal/api"
	"github.com/roshansingh/gorelay/internal/dispatcher"
	"github.com/roshansingh/gorelay/internal/event"
	"github.com/roshansingh/gorelay/internal/store/sqlite"
	"github.com/roshansingh/gorelay/internal/webhook"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	slog.SetDefault(logger)

	store, err := sqlite.New("./data/gorelay.db")
	if err != nil {
		logger.Error("failed to initialize database", "err", err)
		os.Exit(1)
	}
	defer store.Close()

	eventDispatcher := dispatcher.New(store)
	go eventDispatcher.Run(context.Background())

	webhookService := webhook.NewService(store)
	eventService := event.NewService(store)

	handler := api.NewHandler(webhookService, eventService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", api.Health)

	mux.HandleFunc(
		"POST /webhooks",
		handler.CreateWebhook,
	)

	// You can move events onto Handler later too.
	mux.HandleFunc(
		"POST /events",
		handler.CreateEvent,
	)

	logger.Info("starting gorelay", "port", 8080)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Error("server stopped", "err", err)
	}
}

package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/roshansingh/gorelay/internal/api"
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

	webhookService := webhook.NewService(store)

	handler := api.NewHandler(webhookService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", api.Health)

	mux.HandleFunc(
		"POST /webhooks",
		handler.CreateWebhook,
	)

	// You can move events onto Handler later too.
	mux.HandleFunc(
		"POST /events",
		api.AddEvents,
	)

	logger.Info("starting gorelay", "port", 8080)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Error("server stopped", "err", err)
	}
}

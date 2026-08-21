package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/roshansingh/gorelay/internal/api"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", api.Health)

	logger.Info("starting relaygo", "port", 8080)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Error("server stopped", "error", err)
	}
}

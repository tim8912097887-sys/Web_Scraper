package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/tim8912097887-sys/web_scraper/cmd/api"
)

func main() {
	handlerOpts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, handlerOpts))
	slog.SetDefault(logger)

	ctx := context.Background()

	apiConfig := api.ApiConfig{
		Addr:   ":8080",
		Logger: logger,
		ShutdownTimeout: 10 * time.Second,
	}
	api := api.NewAPI(apiConfig)
	if err := api.Run(ctx,api.Mount()); err != nil {
		logger.Error("API server failed", "error", err)
		os.Exit(1)
	}
}
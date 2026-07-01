package main

import (
	"log/slog"
	"os"

	"github.com/tim8912097887-sys/web_scraper/cmd/api"
)

func main() {
	handlerOpts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, handlerOpts))
	slog.SetDefault(logger)

	apiConfig := api.ApiConfig{
		Addr:   ":8080",
		Logger: logger,
	}
	api := api.NewAPI(apiConfig)
	api.Run(api.Mount())
}
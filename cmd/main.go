package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/tim8912097887-sys/web_scraper/internal/scrap"

	"github.com/tim8912097887-sys/web_scraper/cmd/api"
	"github.com/tim8912097887-sys/web_scraper/internal/configs"
	"github.com/tim8912097887-sys/web_scraper/internal/db"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)


func main() {
	handlerOpts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, handlerOpts))
	slog.SetDefault(logger)

	// Load configs
	envConfigs, err := configs.InitConfigs()
	if err != nil {
		logger.Error("Failed to load configs", "error", err)
	}
    
	ctx := context.Background()

	// Connect to the database
	db, err := db.Init(db.DbConfig{DbUrl: envConfigs.DbUrl, Logger: logger, Ctx: ctx})
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	queriesDb := queries.New(db)

	go scrap.StartScraping(queriesDb,5,time.Minute,logger)
	// Create api config and run the API server
	apiConfig := api.ApiConfig{
		Addr:   envConfigs.Addr,
		Logger: logger,
		ShutdownTimeout: 10 * time.Second,
	}
	api := api.NewAPI(apiConfig)
	if err := api.Run(ctx,api.Mount(queriesDb)); err != nil {
		logger.Error("API server failed", "error", err)
		os.Exit(1)
	}
}
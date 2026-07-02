package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
	"github.com/tim8912097887-sys/web_scraper/internal/feed"
	feed_follow "github.com/tim8912097887-sys/web_scraper/internal/feed-follow"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/json"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/middleware"
	"github.com/tim8912097887-sys/web_scraper/internal/user"
)

type v1Api struct {
	apiConfig ApiConfig
}

type ApiConfig struct {
	Addr string
	Logger *slog.Logger
	ShutdownTimeout time.Duration
}

func NewAPI(apiConfig ApiConfig) *v1Api {
	return &v1Api{
		apiConfig: apiConfig,
	}
}

func (a *v1Api) Mount(db *queries.Queries) http.Handler {

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	// User layer setup
	userRepository := user.NewUserRepository(db)
	userService := user.NewUserService(userRepository)
	userHandler := user.NewUserHandler(userService, a.apiConfig.Logger)

	// Mount the v1 API routes
	r.Route("/api/v1/users", func(r chi.Router) {
        userHandler.RegisterRoutes(r)
    })

	// Feed layer setup
	feedRepository := feed.NewFeedRepository(db)
	feedService := feed.NewFeedService(feedRepository)
	feedHandler := feed.NewFeedHandler(feedService, a.apiConfig.Logger)

	// Mount the v1 API routes
	r.Route("/api/v1/feeds", func(r chi.Router) {
		feedHandler.RegisterRoutes(r, middleware.AuthMiddleware, db)
	})

	// Feed follow layer setup
	feedFollowRepository := feed_follow.NewFeedFollowRepository(db)
	feedFollowService := feed_follow.NewFeedFollowService(feedFollowRepository)
	feedFollowHandler := feed_follow.NewFeedFollowHandler(feedFollowService, a.apiConfig.Logger)

	// Mount the v1 API routes
	r.Route("/api/v1/feed-follows", func(r chi.Router) {
		feedFollowHandler.RegisterRoutes(r, middleware.AuthMiddleware, db)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		json.SuccessJson(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
        json.ErrorJson(w, http.StatusNotFound, "Resource not found", "The requested resource could not be found")
    })
	
	return r
}

func (a *v1Api) Run(ctx context.Context, h http.Handler) error {

	server := &http.Server{
		Addr:    a.apiConfig.Addr,
		Handler: h,
		ReadHeaderTimeout: 2 * time.Second,
        WriteTimeout:      10 * time.Second,
        IdleTimeout:       120 * time.Second,
	}
	
	// Channel to notify when the server has initialized faiure
	serverErrorCh := make(chan error, 1)

	go func() {
		a.apiConfig.Logger.Info("Starting API server", slog.String("addr", a.apiConfig.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrorCh <- err
		}
	}()

	// Shutdown channel to listen for termination signals
	shutdownCh := make(chan os.Signal, 1)
	// Notify the serverErrorCh when the shutdown signal is received
	signal.Notify(shutdownCh, os.Interrupt, syscall.SIGTERM)

	defer signal.Stop(shutdownCh)

	select {
	case err := <-serverErrorCh:
		return err
	case <-shutdownCh:
		a.apiConfig.Logger.Info("Shutdown signal received, shutting down API server", slog.String("reason", "shutdown signal received"))
	case <-ctx.Done():
		a.apiConfig.Logger.Info("Shutdown signal received, shutting down API server", slog.String("reason", "context cancelled"))
	}

	ctx, cancel := context.WithTimeout(context.Background(), a.apiConfig.ShutdownTimeout)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		a.apiConfig.Logger.Error("failed to shut down the server",slog.Any("error", err))
		if closeErr := server.Close(); closeErr != nil {
			a.apiConfig.Logger.Error("failed to close the server",slog.Any("error", err))
			return errors.Join(err,closeErr)
		}
		return err
	}

	a.apiConfig.Logger.Info("server shut down gracefully")
	return nil
}
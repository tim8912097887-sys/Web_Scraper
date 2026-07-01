package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type v1Api struct {
	apiConfig ApiConfig
}

type ApiConfig struct {
	Addr string
	Logger *slog.Logger
}

func NewAPI(apiConfig ApiConfig) *v1Api {
	return &v1Api{
		apiConfig: apiConfig,
	}
}

func (a *v1Api) Mount() http.Handler {

	router := chi.NewRouter()

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	return router
}

func (a *v1Api) Run(h http.Handler) error {
	if err := http.ListenAndServe(a.apiConfig.Addr,h); err != nil {
		return err
	}
	a.apiConfig.Logger.Info("API server stopped",slog.String("addr", a.apiConfig.Addr))
	return nil
}
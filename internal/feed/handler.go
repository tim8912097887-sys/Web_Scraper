package feed

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/json"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/middleware"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/validation"
)

type FeedService interface {
	createFeed(ctx context.Context, feed CreateFeedSchema,user queries.User) (FeedDTO, error)
	getFeeds(ctx context.Context) ([]FeedDTO, error)
	getFollowedFeedsByUser(ctx context.Context, user queries.User) ([]FeedDTO, error)
	createFeedFollow(ctx context.Context, feedFollow CreateFeedFollowSchema, user queries.User) (FeedFollowDTO, error)
}

type handler struct {
	feedService FeedService
	logger      *slog.Logger
}

func NewFeedHandler(feedService FeedService, logger *slog.Logger) *handler {
	return &handler{
		feedService: feedService,
		logger:      logger,
	}
}

func (h *handler) RegisterRoutes(c chi.Router, middleware middleware.AuthMiddlewareType, db *queries.Queries) {
	c.Post("/", middleware(h.CreateFeed,db))
	c.Get("/", h.GetFeeds)
	c.Get("/followed", middleware(h.GetFollowedFeedsByUser,db))
	c.Post("/follow", middleware(h.CreateFeedFollow,db))
}

func (h *handler) CreateFeed(w http.ResponseWriter, r *http.Request, user queries.User) {
	
	if user.ID == uuid.Nil {
		h.logger.Error("Unauthorized access attempt", slog.Any("user", user))
		json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "User is not authorized to create a feed")
		return
	}
	var createFeedInput CreateFeedSchema
	var createdFeed FeedDTO
	var err error
	// Validate the request body and bind it to the CreateFeedSchema struct
	createFeedInput, err = validation.BindAndValidate[CreateFeedSchema](r)
	if err != nil {
		h.logger.Error("Failed to bind and validate request", slog.Any("error", err))
		json.ErrorJson(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	createdFeed, err = h.feedService.createFeed(r.Context(), createFeedInput, user)
	if err != nil {
		h.logger.Error("Failed to create feed", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	json.SuccessJson(w, http.StatusCreated, createdFeed)
}

func (h *handler) GetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.feedService.getFeeds(r.Context())
	if err != nil {
		h.logger.Error("Failed to get feeds", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	json.SuccessJson(w, http.StatusOK, feeds)
}

func (h *handler) GetFollowedFeedsByUser(w http.ResponseWriter, r *http.Request, user queries.User) {

    if user.ID == uuid.Nil {
		h.logger.Error("Unauthorized access attempt", slog.Any("user", user))
		json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "User is not authorized to create a feed")
		return
	}

	feeds, err := h.feedService.getFollowedFeedsByUser(r.Context(), user)
	if err != nil {
		h.logger.Error("Failed to get followed feeds", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	json.SuccessJson(w, http.StatusOK, feeds)
}

func (h *handler) CreateFeedFollow(w http.ResponseWriter, r *http.Request, user queries.User) {

	if user.ID == uuid.Nil {
		h.logger.Error("Unauthorized access attempt", slog.Any("user", user))
		json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "User is not authorized to create a feed")
		return
	}

	var createFeedFollowInput CreateFeedFollowSchema
	var createdFeedFollow FeedFollowDTO
	var err error

	// Validate the request body and bind it to the CreateFeedFollowSchema struct
	createFeedFollowInput, err = validation.BindAndValidate[CreateFeedFollowSchema](r)
	if err != nil {
		h.logger.Error("Failed to bind and validate request", slog.Any("error", err))
		json.ErrorJson(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	createdFeedFollow, err = h.feedService.createFeedFollow(r.Context(), createFeedFollowInput, user)
	if err != nil {
		h.logger.Error("Failed to create feed follow", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	json.SuccessJson(w, http.StatusCreated, createdFeedFollow)
}

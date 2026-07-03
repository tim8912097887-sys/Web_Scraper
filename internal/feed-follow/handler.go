package feed_follow

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/json"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/middleware"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/validation"
)

type FeedFollowService interface {
	createFeedFollow(ctx context.Context, feedFollow CreateFeedFollowSchema, user queries.User) (FeedFollowDTO, error)
    deleteFeedFollow(ctx context.Context, feedId uuid.UUID, user queries.User) error
	getFollowedFeedPosts(ctx context.Context, user queries.User) ([]PostDTO, error)
}

type handler struct {
	feedService FeedFollowService
	logger      *slog.Logger
}

func NewFeedFollowHandler(feedFollowService FeedFollowService, logger *slog.Logger) *handler {
	return &handler{
		feedService: feedFollowService,
		logger:      logger,
	}
}

func (h *handler) RegisterRoutes(c chi.Router, middleware middleware.AuthMiddlewareType, db *queries.Queries) {
	c.Post("/", middleware(h.CreateFeedFollow,db))
	c.Delete("/{feed-follow-id}", middleware(h.DeleteFeedFollow,db))
	c.Get("/posts", middleware(h.GetFollowedFeedPosts,db))
}

func (h *handler) GetFollowedFeedPosts(w http.ResponseWriter, r *http.Request, user queries.User) {
	if user.ID == uuid.Nil {
		h.logger.Error("Unauthorized access attempt", slog.Any("user", user))
		json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "User is not authorized to create a feed")
		return
	}

	feedPosts, err := h.feedService.getFollowedFeedPosts(r.Context(), user)
	if err != nil {
		h.logger.Error("Failed to get followed feeds", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	json.SuccessJson(w, http.StatusOK, feedPosts)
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

	if errors.Is(err, ErrFeedNotFound) {
		h.logger.Error("Feed not found", slog.Any("error", err))
		json.ErrorJson(w, http.StatusNotFound, "NOT_FOUND", "Feed not found")
		return
	}

	if err != nil {
		h.logger.Error("Failed to create feed follow", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	json.SuccessJson(w, http.StatusCreated, createdFeedFollow)
}

func (h *handler) DeleteFeedFollow(w http.ResponseWriter, r *http.Request, user queries.User) {
   if user.ID == uuid.Nil {
		h.logger.Error("Unauthorized access attempt", slog.Any("user", user))
		json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "User is not authorized to create a feed")
		return
	}

	var feedFollowIdStr = chi.URLParam(r, "feed-follow-id")
	var err error
	feedFollowId, err := uuid.Parse(feedFollowIdStr)
	if err != nil {
		h.logger.Error("Invalid feed follow ID", slog.Any("error", err))
		json.ErrorJson(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid feed follow ID")
		return
	}
     
	err = h.feedService.deleteFeedFollow(r.Context(), feedFollowId, user)
	
	if errors.Is(err, ErrFeedFollowNotFound) {
		h.logger.Error("Feed follow not found", slog.Any("error", err))
		json.ErrorJson(w, http.StatusNotFound, "NOT_FOUND", "Feed follow not found")
		return
	}

	if errors.Is(err, ErrForbidden) {
		h.logger.Error("Forbidden", slog.Any("error", err))
		json.ErrorJson(w, http.StatusForbidden, "FORBIDDEN", "Forbidden: user does not own this feed follow")
		return
	}

	if err != nil {
		h.logger.Error("Failed to delete feed follow", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	json.SuccessJson(w, http.StatusNoContent, nil)
}
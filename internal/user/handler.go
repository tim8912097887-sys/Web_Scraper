package user

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/json"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/validation"
)

type UserService interface {
    createUser(ctx context.Context, user CreateUserSchema) (UserDTO, error)
}

type handler struct {
	userService UserService
	logger *slog.Logger
}

func NewUserHandler(userService UserService, logger *slog.Logger) *handler {
	return &handler{
		userService: userService,
		logger: logger,
	}
}

func (h *handler) RegisterRoutes(c chi.Router) {
	c.Post("/", h.CreateUser)
}

func (h *handler) CreateUser(w http.ResponseWriter, r *http.Request) {

	var createdUser UserDTO
	var user CreateUserSchema
	var err error
	user, err = validation.BindAndValidate[CreateUserSchema](r)
	if err != nil {
		h.logger.Error("Failed to bind and validate request", slog.Any("error", err))
		json.ErrorJson(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	if createdUser, err = h.userService.createUser(r.Context(), user); err != nil {
		h.logger.Error("Failed to create user", slog.Any("error", err))
		json.ErrorJson(w, http.StatusInternalServerError, "SERVER_ERROR", "Failed to create user")
		return
	}

	json.SuccessJson(w, http.StatusCreated, createdUser)
}
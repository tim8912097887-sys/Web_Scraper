package user

import (
	"context"

	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

type repository struct {
	db *queries.Queries
}

func NewUserRepository(db *queries.Queries) *repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(ctx context.Context, userPayload CreateUserSchema) (queries.User, error) {
	user, err := r.db.CreateUser(ctx, queries.CreateUserParams{
		ID:   uuid.New(),
		Name: userPayload.Name,
	})
	return user, err
}
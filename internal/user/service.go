package user

import (
	"context"

	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

type UserRepository interface {
	CreateUser(ctx context.Context, userPayload CreateUserSchema) (queries.User, error)
}

type service struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *service {
	return &service{repo: repo}
}

func (s *service) createUser(ctx context.Context, userPayload CreateUserSchema) (UserDTO, error) {
	 user, err := s.repo.CreateUser(ctx, userPayload)
	 if err != nil {
		return UserDTO{}, err
	}
	 return s.DataToDTO(user), nil
}

func (s *service) DataToDTO(user queries.User) UserDTO {
	return UserDTO{
		Name:      user.Name,
		APIKey:    user.ApiKey,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
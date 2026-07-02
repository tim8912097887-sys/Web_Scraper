package user

import "time"

type UserPayload struct {
	Name string `json:"name"`
}

type UserDTO struct {
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserSchema struct {
	Name    string `json:"name" validate:"required,min=2,max=100"`
}
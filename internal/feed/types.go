package feed

import "github.com/google/uuid"

type CreateFeedSchema struct {
	Url  string `json:"url" validate:"required,url"`
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type FeedDTO struct {
	ID   uuid.UUID `json:"id"`
	Url  string    `json:"url"`
	Name string    `json:"name"`
}
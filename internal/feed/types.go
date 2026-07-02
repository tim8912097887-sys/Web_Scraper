package feed

import "github.com/google/uuid"

type CreateFeedSchema struct {
	Url  string `json:"url" validate:"required,url"`
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type CreateFeedFollowSchema struct {
	FeedID uuid.UUID `json:"feed_id" validate:"required,uuid"`
}

type FeedDTO struct {
	ID   uuid.UUID `json:"id"`
	Url  string    `json:"url"`
	Name string    `json:"name"`
}

type FeedFollowDTO struct {
	ID     uuid.UUID `json:"id"`
	FeedID uuid.UUID `json:"feed_id"`
	UserID uuid.UUID `json:"user_id"`
}
package feed_follow

import "github.com/google/uuid"

type CreateFeedFollowSchema struct {
	FeedID uuid.UUID `json:"feed_id" validate:"required,uuid"`
}

type DeleteFeedFollowSchema struct {
	FeedID uuid.UUID `json:"feed_id" validate:"required,uuid"`
}


type FeedFollowDTO struct {
	ID     uuid.UUID `json:"id"`
	FeedID uuid.UUID `json:"feed_id"`
	UserID uuid.UUID `json:"user_id"`
}

type PostDTO struct {
	ID   uuid.UUID `json:"id"`
	Url  string    `json:"url"`
	Title string    `json:"title"`
	Description *string    `json:"description"`
}
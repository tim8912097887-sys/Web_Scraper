package feed

import (
	"context"

	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

type repository struct {
	db *queries.Queries
}

func NewFeedRepository(db *queries.Queries) *repository {
	return &repository{db: db}
}

func (r *repository) CreateFeed(ctx context.Context, feedPayload CreateFeedSchema, user queries.User) (queries.Feed, error) {
	feed, err := r.db.CreateFeed(ctx, queries.CreateFeedParams{
		ID:   uuid.New(),
		Url:  feedPayload.Url,
		Name: feedPayload.Name,
		UserID: user.ID,
	})
	return feed, err
}	

func (r *repository) GetFeeds(ctx context.Context) ([]queries.Feed, error) {
	feeds, err := r.db.GetFeeds(ctx)
	return feeds, err
}

func (r *repository) GetFollowedFeedsByUser(ctx context.Context, user queries.User) ([]queries.Feed, error) {
	feeds, err := r.db.GetFeedFollowsByUserID(ctx, user.ID)
	return feeds, err
}

func (r *repository) CreateFeedFollow(ctx context.Context, feedFollowInput CreateFeedFollowSchema, user queries.User) (queries.FeedFollow, error) {
	feedFollow, err := r.db.CreateFeedFollow(ctx, queries.CreateFeedFollowParams{
		ID:   uuid.New(),
		FeedID: feedFollowInput.FeedID,
		UserID: user.ID,
	})
	return feedFollow, err
}
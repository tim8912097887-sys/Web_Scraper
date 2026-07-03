package feed_follow

import (
	"context"

	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

type repository struct {
	db *queries.Queries
}

func NewFeedFollowRepository(db *queries.Queries) *repository {
	return &repository{db: db}
}

func (r *repository) CreateFeedFollow(ctx context.Context, feedFollowInput CreateFeedFollowSchema, user queries.User) (queries.FeedFollow, error) {
	feedFollow, err := r.db.CreateFeedFollow(ctx, queries.CreateFeedFollowParams{
		ID:   uuid.New(),
		FeedID: feedFollowInput.FeedID,
		UserID: user.ID,
	})
	return feedFollow, err
}

func (r *repository) DeleteFeedFollow(ctx context.Context, feedId uuid.UUID, user queries.User) error {
	err := r.db.DeleteFeedFollow(ctx, queries.DeleteFeedFollowParams{
		FeedID: feedId,
		UserID: user.ID,
	})
	return err
}

func (r *repository) GetFeedFollow(ctx context.Context, feedFollowId uuid.UUID) (queries.FeedFollow, error) {
	feedFollow, err := r.db.GetFeedFollow(ctx, feedFollowId)
	return feedFollow, err
}

func (r *repository) GetFeedById(ctx context.Context, feedId uuid.UUID) (queries.Feed, error) {
	feed, err := r.db.GetFeed(ctx, feedId)
	return feed, err
}

func (r *repository) GetFeedPosts(ctx context.Context, user queries.User) ([]queries.Post, error) {
	feedPosts, err := r.db.GetUserFollowedPosts(ctx,user.ID)
	return feedPosts, err
}

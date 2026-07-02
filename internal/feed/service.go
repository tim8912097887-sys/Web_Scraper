package feed

import (
	"context"

	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

type FeedRepository interface {
	CreateFeed(ctx context.Context, feedPayload CreateFeedSchema, user queries.User) (queries.Feed, error)
	GetFeeds(ctx context.Context) ([]queries.Feed, error)
	GetFollowedFeedsByUser(ctx context.Context, user queries.User) ([]queries.Feed, error)
}

type service struct {
	repo FeedRepository
}

func NewFeedService(repo FeedRepository) *service {
	return &service{repo: repo}
}

func (s *service) createFeed(ctx context.Context, feedPayload CreateFeedSchema,user queries.User) (FeedDTO, error) {
	feed, err := s.repo.CreateFeed(ctx, feedPayload, user)
	if err != nil {
		return FeedDTO{}, err
	}
	feedDTO := s.DataToDTO(feed)

	return feedDTO, err
}

func (s *service) getFeeds(ctx context.Context) ([]FeedDTO, error) {
	feeds, err := s.repo.GetFeeds(ctx)
	if err != nil {
		return nil, err
	}
	var feedDTOs []FeedDTO
	for _, feed := range feeds {
		feedDTOs = append(feedDTOs, s.DataToDTO(feed))
	}
	return feedDTOs, nil
}

func (s *service) getFollowedFeedsByUser(ctx context.Context, user queries.User) ([]FeedDTO, error) {
	feeds, err := s.repo.GetFollowedFeedsByUser(ctx, user)
	if err != nil {
		return nil, err
	}
	var feedDTOs []FeedDTO
	for _, feed := range feeds {
		feedDTOs = append(feedDTOs, s.DataToDTO(feed))
	}
	return feedDTOs, nil
}

func (s *service) DataToDTO(feed queries.Feed) FeedDTO {
	return FeedDTO{
		ID:   feed.ID,
		Url:  feed.Url,
		Name: feed.Name,
	}
}
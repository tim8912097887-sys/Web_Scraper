package feed_follow

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

var (
	ErrFeedFollowNotFound = errors.New("feed follow not found")
    ErrFeedNotFound = errors.New("feed not found")
	ErrForbidden = errors.New("Forbidden: user does not own this feed follow")
)

type FeedFollowRepository interface {
	CreateFeedFollow(ctx context.Context, feedFollow CreateFeedFollowSchema, user queries.User) (queries.FeedFollow, error)
    DeleteFeedFollow(ctx context.Context, feedId uuid.UUID, user queries.User) error
	GetFeedFollow(ctx context.Context, feedFollowId uuid.UUID) (queries.FeedFollow, error)
	GetFeedById(ctx context.Context, feedId uuid.UUID) (queries.Feed, error)
	GetFeedPosts(ctx context.Context, user queries.User) ([]queries.Post, error)
}

type service struct {
	repo FeedFollowRepository
}

func NewFeedFollowService(repo FeedFollowRepository) *service {
	return &service{repo: repo}
}

func (s *service) getFollowedFeedPosts(ctx context.Context, user queries.User) ([]PostDTO, error) {
	feedPosts, err := s.repo.GetFeedPosts(ctx, user)
	if err != nil {
		return nil, err
	}
	var postDTOs []PostDTO
	for _, post := range feedPosts {
		postDTOs = append(postDTOs, s.PostDataToDTO(post))
	}
	return postDTOs, nil
}

func (s *service) createFeedFollow(ctx context.Context, feedFollow CreateFeedFollowSchema, user queries.User) (FeedFollowDTO, error) {
	// Check if the feed follow already exists
	existingFeedFollow, err := s.repo.GetFeedById(ctx, feedFollow.FeedID)
	if err != nil {
		return FeedFollowDTO{}, err
	}
	if existingFeedFollow.ID == uuid.Nil {
		return FeedFollowDTO{}, ErrFeedNotFound
	}
	feedFollowData, err := s.repo.CreateFeedFollow(ctx, feedFollow, user)
	if err != nil {
		return FeedFollowDTO{}, err
	}
	feedFollowDTO := s.DataToDTO(feedFollowData)
	return feedFollowDTO, nil	
}


func (s *service) deleteFeedFollow(ctx context.Context, feedFollowId uuid.UUID, user queries.User) error {
	feedFollow, err := s.repo.GetFeedFollow(ctx, feedFollowId)
	if err != nil {
		return err
	}
	if feedFollow.ID == uuid.Nil {
		return ErrFeedFollowNotFound
	}

	if feedFollow.UserID != user.ID {
		return ErrForbidden
	}
	return s.repo.DeleteFeedFollow(ctx, feedFollow.FeedID, user)
}


func (s *service) DataToDTO(feedFollow queries.FeedFollow) FeedFollowDTO {
	return FeedFollowDTO{
		ID:     feedFollow.ID,
		FeedID: feedFollow.FeedID,
		UserID: feedFollow.UserID,
	}
}

func (s *service) PostDataToDTO(post queries.Post) PostDTO {
	
	var description *string
	if post.Description.Valid {
		description = &post.Description.String
	}
	return PostDTO{
		ID:        post.ID,
		Title:     post.Title,
		Url:       post.Url,
		Description: description,
	}
}
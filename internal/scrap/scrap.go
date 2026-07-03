package scrap

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
)

func StartScraping(
	db *queries.Queries,
	concurrency int,
	timeBetweenRequests time.Duration,
	logger *slog.Logger,
) {

	logger.Info("Scraping started", slog.Int("concurrency", concurrency), slog.Duration("timeBetweenRequests", timeBetweenRequests))
	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		feed, err := db.GetNextFeedsToFetch(context.Background(),int32(concurrency))
		if err != nil {
			logger.Error("Failed to get next feeds to fetch", "error", err)
			continue
		}

		wg := &sync.WaitGroup{}
        
		for _, f := range feed {
			wg.Add(1)
			go scrapFeed(db, wg, f, logger)
		}
		wg.Wait()
		
	}

}

func scrapFeed(
	db *queries.Queries,
	wg *sync.WaitGroup,
	feed queries.Feed,
	logger *slog.Logger,
) {
	defer wg.Done()
	err := db.UpdateFeedLastFetchedAt(context.Background(),feed.ID)
	
	if err != nil {
		logger.Error("Failed to update feed last fetched at", "error", err)
		return
	}

	fetchFeed,err := UrlToFeed(feed.Url)

	if err != nil {
		logger.Error("Failed to fetch feed", "error", err)
		return
	}

	for _,post := range fetchFeed.Channel.Item {
		var err error
		// Handle null for description
		description := sql.NullString{}
		if post.Description != "" {
			description.String = post.Description
			description.Valid = true
		}

		t, err := time.Parse(time.RFC1123Z,post.PubDate)
		if err != nil {
			logger.Error("Failed to parse date", "error", err)
			continue
		}

		_, err = db.CreatePost(context.Background(),queries.CreatePostParams{
			ID:        uuid.New(),
			Title:     post.Title,
			Url:       post.Link,
			FeedID:    feed.ID,
			PublishedAt: t,
			Description: description,
		})

		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			logger.Error("Failed to create post", "error", err)
			return
		}
	}

	logger.Info("Finished scraping feed", "name", feed.Name,"length", len(fetchFeed.Channel.Item))
}
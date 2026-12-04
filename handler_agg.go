package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/egvist/gator/internal/database"
	"github.com/google/uuid"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("agg requires a duration")
	}

	timeBetweenRequests, err := time.ParseDuration(
		cmd.args[0],
	)
	if err != nil {
		return err
	}

	if timeBetweenRequests <= 0 {
		return fmt.Errorf("duration must be positive")
	}

	fmt.Printf(
		"Collecting feeds every %s\n",
		timeBetweenRequests,
	)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Printf("Could not get next feed: %v", err)
		return
	}

	err = s.db.MarkFeedFetched(ctx, feed.ID)
	if err != nil {
		log.Printf("Could not mark feed as fetched: %v", err)
		return
	}

	fmt.Printf("Fetching feed: %s\n", feed.Name)
	fmt.Printf("URL: %s\n", feed.Url)

	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		log.Printf("Could not fetch feed: %v", err)
		return
	}

	for _, item := range rssFeed.Channel.Item {
		if item.Title == "" || item.Link == "" {
			continue
		}

		now := time.Now()

		params := database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: now,
			UpdatedAt: now,
			Title:     item.Title,
			Url:       item.Link,

			Description: sql.NullString{
				String: item.Description,
				Valid:  item.Description != "",
			},

			PublishedAt: parsePublishedAt(item.PubDate),
			FeedID:      feed.ID,
		}

		err := s.db.CreatePost(ctx, params)
		if err != nil {
			log.Printf(
				"Could not save post %s: %v",
				item.Title,
				err,
			)
			continue
		}
	}

	fmt.Printf("Finished processing %s\n", feed.Name)
}

func parsePublishedAt(value string) sql.NullTime {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC822Z,
		time.RFC822,
		time.RFC850,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
	}

	for _, layout := range layouts {
		parsedTime, err := time.Parse(layout, value)

		if err == nil {
			return sql.NullTime{
				Time:  parsedTime.UTC(),
				Valid: true,
			}
		}
	}

	return sql.NullTime{
		Valid: false,
	}
}

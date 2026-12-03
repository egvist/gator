package main

import (
	"context"
	"fmt"
	"time"

	"github.com/egvist/gator/internal/database"
    "github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command) error {
    if len(cmd.args) != 2 {
        return fmt.Errorf("addfeed requires a name and a URL")
    }

    ctx := context.Background()

    user, err := s.db.GetUser(
        ctx,
        s.cfg.CurrentUserName,
    )
    if err != nil {
        return err
    }

    name := cmd.args[0]
    url := cmd.args[1]

    now := time.Now()

    params := database.CreateFeedParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        Name:      name,
        Url:       url,
        UserID:    user.ID,
    }

    feed, err := s.db.CreateFeed(ctx, params)
    if err != nil {
        return err
    }

    followParams := database.CreateFeedFollowParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        UserID:    user.ID,
        FeedID:    feed.ID,
    }

    feedFollow, err := s.db.CreateFeedFollow(
        ctx,
        followParams,
    )
    if err != nil {
        return err
    }

    fmt.Println("Feed created successfully")
    fmt.Printf("Feed details: %+v\n", feed)

    fmt.Printf(
        "%s is now following %s\n",
        feedFollow.UserName,
        feedFollow.FeedName,
    )

    return nil
}


func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return fmt.Errorf("feeds does not take any arguments")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("Name: %s\n", feed.FeedName)
		fmt.Printf("URL: %s\n", feed.FeedUrl)
		fmt.Printf("Created by %s\n", feed.UsersName)
		fmt.Println("---------------------------")
	}

	return nil
}
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/egvist/gator/internal/database"
    "github.com/google/uuid"
)

func handlerFollow(s *state, cmd command) error {
    if len(cmd.args) != 1 {
        return fmt.Errorf("follow requires a URL")
    }

    ctx := context.Background()

    user, err := s.db.GetUser(
        ctx,
        s.cfg.CurrentUserName,
    )
    if err != nil {
        return err
    }

    feed, err := s.db.GetFeedByURL(
        ctx,
        cmd.args[0],
    )
    if err != nil {
        return err
    }

    now := time.Now()

    params := database.CreateFeedFollowParams{
        ID:        uuid.New(),
        CreatedAt: now,
        UpdatedAt: now,
        UserID:    user.ID,
        FeedID:    feed.ID,
    }

    feedFollow, err := s.db.CreateFeedFollow(
        ctx,
        params,
    )
    if err != nil {
        return err
    }

    fmt.Printf(
        "%s is now following %s\n",
        feedFollow.UserName,
        feedFollow.FeedName,
    )

    return nil
}


func handlerFollowing(s *state, cmd command) error {
    if len(cmd.args) != 0 {
        return fmt.Errorf(
            "following does not take any arguments",
        )
    }

    ctx := context.Background()

    user, err := s.db.GetUser(
        ctx,
        s.cfg.CurrentUserName,
    )
    if err != nil {
        return err
    }

    feedFollows, err := s.db.GetFeedFollowsForUser(
        ctx,
        user.ID,
    )
    if err != nil {
        return err
    }

    for _, feedFollow := range feedFollows {
        fmt.Printf("* %s\n", feedFollow.FeedName)
    }

    return nil
}
package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/egvist/gator/internal/database"
)

func handlerBrowse(
	s *state,
	cmd command,
	user database.User,
) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("browse accepts an optional limit")
	}

	limit := int32(2)

	if len(cmd.args) == 1 {
		parsedLimit, err := strconv.ParseInt(
			cmd.args[0],
			10,
			32,
		)
		if err != nil {
			return err
		}

		if parsedLimit <= 0 {
			return fmt.Errorf("limit must be positive")
		}

		limit = int32(parsedLimit)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		params,
	)
	if err != nil {
		return err
	}

	if len(posts) == 0 {
		fmt.Println("No posts found.")
		return nil
	}

	for _, post := range posts {
		fmt.Println("--------------------")
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)

		if post.PublishedAt.Valid {
			fmt.Printf(
				"Published: %s\n",
				post.PublishedAt.Time.Format(
					"2006-01-02 15:04:05",
				),
			)
		}

		if post.Description.Valid {
			fmt.Printf(
				"Description: %s\n",
				post.Description.String,
			)
		}
	}

	return nil
}

package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Schuh93/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if !(len(cmd.Args) == 0 || len(cmd.Args) == 1) {
		return fmt.Errorf("usage: %s <limit> (optional)", cmd.Name)
	}
	limit := 2
	if len(cmd.Args) == 1 {
		specifiedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = specifiedLimit
	}
	postsForUserParams := database.GetPostsForUserParams{
		Name:  user.Name,
		Limit: int32(limit),
	}
	posts, err := s.db.GetPostsForUser(context.Background(), postsForUserParams)
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	for _, post := range posts {
		printPost(post)
	}

	return nil
}

func printPost(post database.Post) {
	fmt.Printf("* ID:            %s\n", post.ID)
	fmt.Printf("* Created:       %v\n", post.CreatedAt)
	fmt.Printf("* Updated:       %v\n", post.UpdatedAt)
	fmt.Printf("* Title:         %s\n", post.Title)
	fmt.Printf("* URL:           %s\n", post.Url)
	fmt.Printf("* Description:   %s\n", post.Description.String)
	if post.PublishedAt.Valid {
		fmt.Printf("* Published: %v\n", post.PublishedAt.Time)
	} else {
		fmt.Printf("* Published: (unknown)\n")
	}
	fmt.Printf("* Feed ID:       %s\n", post.FeedID)

}

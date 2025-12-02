package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Schuh93/gator/internal/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <time_between_reqs>", cmd.Name)
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}
	log.Printf("Collecting Feeds every %s...\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)

	scrapeFeeds(s)

	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func scrapeFeeds(s *state) {
	ctx := context.Background()
	feed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Println("couldn't get next feed: %w", err)
		return
	}
	log.Println("Found a feed to fetch!")

	if _, err := s.db.MarkFeedFetched(ctx, feed.ID); err != nil {
		log.Printf("couldn't mark feed %s as fetched: %v", feed.Name, err)
		return
	}

	rssFeed, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		log.Printf("couldn't fetch RSS feed %s: %v", feed.Name, err)
		return
	}

	insertedCount := 0
	for _, item := range rssFeed.Channel.Item {
		t := parsePubDate(item.PubDate)
		postParams := database.CreatePostParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Title:     item.Title,
			Url:       item.Link,
			Description: sql.NullString{
				String: item.Description,
				Valid:  item.Description != "",
			},
			PublishedAt: t,
			FeedID:      feed.ID,
		}
		post, err := s.db.CreatePost(ctx, postParams)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				continue
			}
			log.Printf("couldn't create post %s: %v", postParams.Title, err)
			continue
		}
		log.Printf("created post %s (%s)", post.Title, post.Url)
		insertedCount += 1

	}
	log.Printf("Feed %s collected, %v posts found", feed.Name, insertedCount)
}

func parsePubDate(pubDate string) sql.NullTime {
	if pubDate == "" {
		return sql.NullTime{
			Valid: false,
		}
	}
	t, err := time.Parse(time.RFC1123, pubDate)
	if err != nil {
		log.Printf("couldn't parse pubDate %q: %v", pubDate, err)
		return sql.NullTime{
			Valid: false,
		}
	}
	return sql.NullTime{
		Time:  t,
		Valid: true,
	}
}

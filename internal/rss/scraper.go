package rss

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/database"
	"github.com/google/uuid"
)

func ScrapeFeeds(state *state.State, ctx context.Context) error {
	feed, err := state.Db.GetNextFeedToFetch(ctx)
	if err != nil {
		return err
	}
	err = state.Db.MarkFeedFetched(ctx, database.MarkFeedFetchedParams{
		ID: feed.ID,
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
	})

	if err != nil {
		fmt.Println("ERROR", err.Error())
		return err
	}

	feedContent, err := FetchFeed(ctx, feed.Url)

	for _, item := range feedContent.Channel.Item {
		addPost(ctx, state, feed.ID, item)
	}

	return nil
}

func addPost(ctx context.Context, state *state.State, feedId uuid.UUID, item RSSItem) {

	parsedPublicationDate, err := time.Parse(time.RFC1123, item.PubDate)

	var publishedAt sql.NullTime
	if err != nil {
		publishedAt = sql.NullTime{
			Valid: false,
		}
	} else {
		publishedAt = sql.NullTime{
			Time:  parsedPublicationDate.UTC(),
			Valid: true,
		}
	}
	_, err = state.Db.CreatePost(ctx, database.CreatePostParams{
		ID:     uuid.New(),
		FeedID: feedId,
		Title:  item.Title,
		Url:    item.Link,
		Description: sql.NullString{
			String: item.Description,
			Valid:  true,
		},
		PublishedAt: publishedAt,
	})

	if err != nil {
		if !strings.Contains(err.Error(), "23505") {
			fmt.Println("Something went wrong... + ", err.Error())
		}
	}
}

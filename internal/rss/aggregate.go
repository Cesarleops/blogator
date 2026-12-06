package rss

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/database"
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
		fmt.Println(item.Title)
	}

	return nil
}

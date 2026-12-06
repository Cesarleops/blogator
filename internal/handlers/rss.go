package handlers

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/database"
	"github.com/Cesarleops/blogator/internal/rss"
	"github.com/google/uuid"
)

func AggHandler(state *state.State, cmd commands.Command) error {

	if !validateArgsCount(cmd.Args, 1) {
		return errors.New("usage agg <time between reqs>")
	}

	duration, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return err
	}
	fmt.Println("Collecting feeds every " + duration.String())
	ctx := context.Background()
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	rss.ScrapeFeeds(state, ctx) // start  immediately the first scrap

	for {
		select {
		case t := <-ticker.C:
			fmt.Println("Collecting... " + t.String())
			rss.ScrapeFeeds(state, ctx)
		}
	}

}

func AddHandler(state *state.State, cmd commands.Command, user database.User) error {

	if !validateArgsCount(cmd.Args, 2) {
		return errors.New("Not enought arguments. usage: addfeed <name> <url>")
	}

	ctx := context.Background()

	feed, err := state.Db.CreateFeed(ctx, database.CreateFeedParams{
		ID:     uuid.New(),
		UserID: user.ID,
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
	})

	if err != nil {
		return err
	}

	_, err = state.Db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	if err != nil {
		return err
	}

	fmt.Printf("%+v \n", feed)
	return nil
}

func ListHandler(state *state.State, cmd commands.Command) error {
	ctx := context.Background()

	feeds, err := state.Db.GetFeeds(ctx)

	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println(feed.Name)
		fmt.Println(feed.Url)
		fmt.Println(feed.UserName)
	}

	return nil
}

func FollowHandler(state *state.State, cmd commands.Command, user database.User) error {

	if !validateArgsCount(cmd.Args, 1) {
		return errors.New("usage follow <url>")
	}

	ctx := context.Background()
	url := cmd.Args[0]

	feed, err := state.Db.GetFeedByUrl(ctx, url)
	if err != nil {
		return err
	}

	follow, err := state.Db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	if err != nil {
		return err
	}

	fmt.Println(follow.UserName)
	fmt.Println(follow.FeedName)
	return nil
}

func FollowingHandler(state *state.State, cmd commands.Command, user database.User) error {
	if !validateArgsCount(cmd.Args, 0) {
		return errors.New("usage: following")
	}

	ctx := context.Background()

	following, err := state.Db.GetFeedFollowsForUser(ctx, user.ID)

	if err != nil {
		return err
	}

	for _, follow := range following {
		fmt.Println(follow.FeedName)
	}

	return nil
}

func UnfollowHandler(state *state.State, cmd commands.Command, user database.User) error {

	if !validateArgsCount(cmd.Args, 1) {
		return errors.New("usage: unfollow <url>")
	}

	ctx := context.Background()

	feed, err := state.Db.GetFeedByUrl(ctx, cmd.Args[0])
	if err != nil {
		return err
	}
	err = state.Db.DeleteFeedFollow(ctx, database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	return nil
}

func BrowseHandler(state *state.State, cmd commands.Command, user database.User) error {

	var limit int

	if !validateArgsCount(cmd.Args, 1) {
		limit = 2
	} else {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])

		if err != nil {
			fmt.Println("Provide a valid limit")
			return err
		}
		limit = parsedLimit
	}

	posts, err := state.Db.GetUserPosts(context.Background(), database.GetUserPostsParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})

	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post.Title)
	}

	return nil
}

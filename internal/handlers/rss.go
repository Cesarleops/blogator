package handlers

import (
	"context"
	"errors"
	"fmt"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/database"
	"github.com/Cesarleops/blogator/internal/rss"
	"github.com/google/uuid"
)

func HandleAgg(state *state.State, cmd commands.Command) error {

	// if len(cmd.Args) < 1 {
	// 	return errors.New("usage agg <url>")
	// }

	ctx := context.Background()
	feed, err := rss.FetchFeed(ctx, "https://www.wagslane.dev/index.xml")

	if err != nil {
		return err
	}

	fmt.Printf("%+v\n", feed)

	return nil

}

func AddHandler(state *state.State, cmd commands.Command) error {

	if !validateArgsCount(cmd.Args, 2) {
		return errors.New("Not enought arguments. usage: addfeed <name> <url>")
	}

	ctx := context.Background()

	user, err := state.Db.GetUser(ctx, state.Cfg.Username)

	if err != nil {
		return err
	}
	feed, err := state.Db.CreateFeed(ctx, database.CreateFeedParams{
		ID:     uuid.New(),
		UserID: user.ID,
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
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

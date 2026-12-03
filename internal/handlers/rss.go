package handlers

import (
	"context"
	// "errors"
	"fmt"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/rss"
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

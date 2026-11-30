package handlers

import (
	"context"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
)

func Reset(state *state.State, cmd commands.Command) error {
	ctx := context.Background()
	err := state.Db.DeleteUsers(ctx)
	if err != nil {
		return err
	}
	return nil
}

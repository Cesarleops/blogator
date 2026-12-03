package middlewares

import (
	"context"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/database"
)

func LoggedIn(handler func(state *state.State, cmd commands.Command, user database.User) error) func(state *state.State, cmd commands.Command) error {

	return func(state *state.State, cmd commands.Command) error {
		ctx := context.Background()
		user, err := state.Db.GetUser(ctx, state.Cfg.Username)
		if err != nil {
			return err
		}
		return handler(state, cmd, user)
	}
}

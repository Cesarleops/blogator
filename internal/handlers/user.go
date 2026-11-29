package handlers

import (
	"errors"
	"fmt"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
)

func LoginHandler(state *state.State, cmd commands.Command) error {
	if len(cmd.Args) < 1 {
		return errors.New("Not enought arguments. usage: login <username>")
	}
	state.Cfg.SetUser(cmd.Args[0])

	fmt.Println("username set")

	return nil
}

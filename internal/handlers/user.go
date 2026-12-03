package handlers

import (
	"context"
	"errors"
	"fmt"
	"time"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/config"
	"github.com/Cesarleops/blogator/internal/database"
	"github.com/google/uuid"
)

func LoginHandler(state *state.State, cmd commands.Command) error {

	if !validateArgsCount(cmd.Args, 1) {
		return errors.New("Not enought arguments. usage: login <username>")
	}
	ctx := context.Background()

	username := cmd.Args[0]
	_, err := state.Db.GetUser(ctx, username)
	if err != nil {
		return err
	}

	state.Cfg.SetUser(username)

	return nil
}

func RegisterHandler(state *state.State, cmd commands.Command) error {
	if !validateArgsCount(cmd.Args, 1) {
		return errors.New("Not enought arguments. usage: register <username>")
	}
	ctx := context.Background()
	params := database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.Args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	newUser, err := state.Db.CreateUser(ctx, params)
	if err != nil {
		return err
	}

	err = state.Cfg.SetUser(newUser.Name)

	if err != nil {
		return err
	}

	return nil
}

func PrintConfigHandler(state *state.State, cmd commands.Command) error {

	config.Print()
	return nil
}

func GetUsersHandler(state *state.State, cmd commands.Command) error {
	ctx := context.Background()
	users, err := state.Db.GetUsers(ctx)

	if err != nil {
		return err
	}
	for _, user := range users {
		if user.Name == state.Cfg.Username {
			fmt.Printf("* %s (current)\n", user.Name)

		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func validateArgsCount(args []string, expectedCount int) bool {
	return len(args) == expectedCount
}

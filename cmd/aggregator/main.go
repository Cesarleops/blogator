package main

import (
	"fmt"
	"os"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/config"
	"github.com/Cesarleops/blogator/internal/handlers"
)

func main() {

	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Provide enough arguments")
		os.Exit(1)
	}

	name, arguments := args[0], args[1:]

	cfg := config.Read()

	state := state.New(&cfg)

	appCommands := commands.New()

	appCommands.Register("login", handlers.LoginHandler)

	err := appCommands.Run(&state, commands.Command{
		Name: name,
		Args: arguments,
	})

	if err != nil {
		fmt.Println("Error running command: " + err.Error())
		os.Exit(1)
	}

	config.Print()
}

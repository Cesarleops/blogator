package main

import (
	"fmt"
	"os"

	"database/sql"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/config"
	"github.com/Cesarleops/blogator/internal/database"
	"github.com/Cesarleops/blogator/internal/handlers"
	"github.com/Cesarleops/blogator/internal/middlewares"
	_ "github.com/lib/pq"
)

func main() {

	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("Provide enough arguments")
		os.Exit(1)
	}
	name, arguments := args[0], args[1:]

	cfg := config.Read()

	if cfg.DbUrl == "" {
		fmt.Println("Database url is missing from the config file")
		os.Exit(1)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)

	if err != nil {
		fmt.Println("Failed to connect to database: " + err.Error())
		os.Exit(1)
	}

	state := state.New(&cfg)

	state.Db = database.New(db)

	appCommands := commands.New()

	appCommands.Register("login", handlers.LoginHandler)
	appCommands.Register("register", handlers.RegisterHandler)
	appCommands.Register("reset", handlers.Reset)
	appCommands.Register("users", handlers.GetUsersHandler)
	appCommands.Register("agg", handlers.AggHandler)
	appCommands.Register("addfeed", middlewares.LoggedIn(handlers.AddHandler))
	appCommands.Register("feeds", handlers.ListHandler)
	appCommands.Register("config", handlers.PrintConfigHandler)
	appCommands.Register("follow", middlewares.LoggedIn(handlers.FollowHandler))
	appCommands.Register("following", middlewares.LoggedIn(handlers.FollowingHandler))
	appCommands.Register("unfollow", middlewares.LoggedIn(handlers.UnfollowHandler))
	appCommands.Register("browse", middlewares.LoggedIn(handlers.BrowseHandler))
	
	err = appCommands.Run(&state, commands.Command{
		Name: name,
		Args: arguments,
	})

	if err != nil {
		fmt.Println("Error running command: " + err.Error())
		os.Exit(1)
	}

}

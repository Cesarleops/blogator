package main

import (
	"fmt"
	"os"

	"database/sql"

	state "github.com/Cesarleops/blogator/internal"
	"github.com/Cesarleops/blogator/internal/cli"
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/config"
	"github.com/Cesarleops/blogator/internal/database"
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

	cli := cli.New()

	err = cli.Run(&state, commands.Command{
		Name: name,
		Args: arguments,
	})

	if err != nil {
		fmt.Println("Error running command: " + err.Error())
		os.Exit(1)
	}

}

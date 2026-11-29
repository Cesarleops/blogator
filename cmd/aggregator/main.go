package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/Cesarleops/blogator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {

	cfg := config.Read()

	if cfg.DbUrl == "" {
		fmt.Println("The db url is not set.")
		os.Exit(1)
	}

	u, err := user.Current()

	if err != nil {
		os.Exit(1)
	}

	err = cfg.SetUser(u.Username)

	if err != nil {

		fmt.Println(err.Error())
		os.Exit(1)
	}

	config.Print()

}

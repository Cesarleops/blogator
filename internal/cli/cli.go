package cli

import (
	"github.com/Cesarleops/blogator/internal/commands"
	"github.com/Cesarleops/blogator/internal/handlers"
	"github.com/Cesarleops/blogator/internal/middlewares"
)

func New() commands.Commands {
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

	return appCommands
}

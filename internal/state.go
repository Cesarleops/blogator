package state

import (
	"github.com/Cesarleops/blogator/internal/config"
	"github.com/Cesarleops/blogator/internal/database"
)

type State struct {
	Cfg *config.Config
	Db  *database.Queries
}

func New(cfg *config.Config) State {
	return State{
		Cfg: cfg,
	}
}

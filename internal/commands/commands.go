package commands

import (
	"errors"

	state "github.com/Cesarleops/blogator/internal"
)

type handler func(state *state.State, cmd Command) error

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	handlers map[string]handler
}

func New() Commands {
	return Commands{
		handlers: make(map[string]handler),
	}
}
func (cmds *Commands) Register(name string, fn handler) {
	cmds.handlers[name] = fn
}

func (cmds *Commands) Run(state *state.State, cmd Command) error {
	handler, ok := cmds.handlers[cmd.Name]
	if !ok {
		return errors.New("Handler not registered for " + cmd.Name)
	}

	err := handler(state, cmd)
	if err != nil {
		return err
	}
	return nil
}

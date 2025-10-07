package command

import (
	"errors"
	"strings"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

type Command interface {
	Execute(args []string, db *store.Store) entities.Result
}

var commands = map[string]Command{}

func ExecuteCommand(input string, db *store.Store) entities.Result {
	parts := strings.Fields(input)

	if len(parts) == 0 {
		return entities.NewResult(nil, errors.New("empty command"))
	}

	name, args := strings.ToUpper(parts[0]), parts[1:]
	if cmd, exists := commands[name]; exists {
		return cmd.Execute(args, db)
	}

	return entities.NewResult(nil, errors.New("unknown command"))
}

func registerCommand(name string, cmd Command) {
	commands[strings.ToUpper(name)] = cmd
}

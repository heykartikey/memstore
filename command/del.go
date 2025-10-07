package command

import (
	"context"
	"errors"
	"log/slog"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

type delCommand struct{}

func (c delCommand) Execute(args []string, store *store.Store) entities.Result {
	if len(args) != 1 {
		return entities.NewResult(nil, errors.New("malformed command"))
	}

	key := args[0]

	if value, ok := store.DB.Load(key); ok {
		v, ok := value.(entities.Entry)
		if !ok {
			return entities.NewResult(nil, errors.New("type assertion failed"))
		}

		if v.IsExpired() {
			store.DB.Delete(key)
			return entities.NewResult("0", nil)
		}

		store.DB.Delete(key)
		return entities.NewResult("1", nil)
	}

	return entities.NewResult("0", nil)
}

func init() {
	slog.Log(context.Background(), slog.LevelInfo, "Register Del Command")
	registerCommand("DEL", delCommand{})
}

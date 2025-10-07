package command

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/heykartikey/memstore/entities"
	s "github.com/heykartikey/memstore/store"
)

type ttlCommand struct{}

func (c ttlCommand) Execute(args []string, store *s.Store) entities.Result {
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
			return entities.NewResult(nil, nil)
		}

		if v.ExpiresAt.IsZero() {
			return entities.NewResult(strconv.Itoa(-1), nil)
		}

		ttl := strconv.Itoa(int(time.Until(v.ExpiresAt).Seconds()))
		return entities.NewResult(ttl, nil)
	}

	return entities.NewResult(nil, nil)
}

func init() {
	slog.Log(context.Background(), slog.LevelInfo, "Register TTL Command")
	registerCommand("ttl", ttlCommand{})
}

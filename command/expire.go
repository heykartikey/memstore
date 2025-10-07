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

type expireCommand struct{}

func (c expireCommand) Execute(args []string, store *s.Store) entities.Result {
	if len(args) != 2 {
		return entities.NewResult(nil, errors.New("malformed command"))
	}

	key := args[0]
	ttlStr := args[1]

	ttlSeconds, err := strconv.Atoi(ttlStr)
	if err != nil || ttlSeconds < 0 {
		return entities.NewResult(nil, errors.New("invalid TTL value"))
	}

	if value, ok := store.DB.Load(key); ok {
		v, ok := value.(entities.Entry)
		if !ok {
			return entities.NewResult(nil, errors.New("type assertion failed"))
		}

		if v.IsExpired() {
			store.DB.Delete(key)
			return entities.NewResult("0", nil)
		}

		if ttlSeconds == 0 {
			store.DB.Store(key, entities.Entry{Data: v.Data})
			return entities.NewResult("1", nil)
		}

		v.ExpiresAt = time.Now().Add(time.Duration(ttlSeconds) * time.Second)
		store.DB.Store(key, v)
		store.ExpiryChan <- s.ExpiringKey{Key: key, ExpiresAt: v.ExpiresAt}

		return entities.NewResult("1", nil)
	}

	return entities.NewResult("0", nil)
}

func init() {
	slog.Log(context.Background(), slog.LevelInfo, "Register Expire Command")
	registerCommand("expire", expireCommand{})
}

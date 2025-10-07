package command

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/heykartikey/memstore/entities"
	s "github.com/heykartikey/memstore/store"
)

type setCommand struct{}

func (c setCommand) Execute(args []string, store *s.Store) entities.Result {
	if len(args) != 2 && len(args) != 4 {
		return entities.NewResult(nil, errors.New("malformed command"))
	}

	key := args[0]
	value := args[1]

	if len(args) == 2 {
		store.DB.Store(key, entities.Entry{Data: value})
		return entities.NewResult("OK", nil)
	}

	if len(args) == 4 {
		if strings.ToUpper(args[2]) != "EX" {
			return entities.NewResult(nil, errors.New("malformed command"))
		}

		expirySeconds, err := strconv.Atoi(args[3])

		if err != nil || expirySeconds <= 0 {
			return entities.NewResult(nil, errors.New("invalid expiry time"))
		}

		expiryTime := time.Now().Add(time.Duration(expirySeconds) * time.Second)

		store.DB.Store(key, entities.Entry{Data: value, ExpiresAt: expiryTime})
		store.ExpiryChan <- s.ExpiringKey{Key: key, ExpiresAt: expiryTime}

		return entities.NewResult("OK", nil)
	}

	return entities.NewResult(nil, errors.New("malformed command"))
}

func init() {
	slog.Log(context.Background(), slog.LevelInfo, "Register Set Command")
	registerCommand("set", setCommand{})
}

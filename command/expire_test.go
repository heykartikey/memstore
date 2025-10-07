package command

import (
	"strconv"
	"testing"
	"time"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

func TestExpire(t *testing.T) {
	store := store.NewStore()
	store.DB.Store("a", entities.Entry{Data: "b"})
	store.DB.Store("b", entities.Entry{Data: "c"})

	cmd := expireCommand{}

	tests := []struct {
		name     string
		key      string
		wantData string
		isNil    bool
		timeout  int
	}{
		{
			name:     "expired_key",
			key:      "a",
			wantData: "nil",
			isNil:    true,
			timeout:  2,
		},
		{
			name:     "non-expired_key",
			key:      "b",
			wantData: "c",
			isNil:    true,
			timeout:  10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd.Execute([]string{tt.key, strconv.Itoa(tt.timeout)}, store)
			time.Sleep(time.Duration(tt.timeout+1) * time.Second)

			get := getCommand{}

			rs := get.Execute([]string{tt.key}, store)

			if tt.isNil && !rs.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", tt.key, rs.Data, tt.wantData)
			}

			if !tt.isNil && rs.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", tt.key, rs.Data, tt.wantData)
			}
		})
	}
}

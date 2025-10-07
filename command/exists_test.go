package command

import (
	"testing"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

func TestExistsCommand(t *testing.T) {
	store := store.NewStore()
	store.DB.Store("a", entities.Entry{Data: "nil"})

	cmd := existsCommand{}

	tests := []struct {
		name     string
		key      string
		wantData string
	}{
		{
			name:     "existing key",
			key:      "a",
			wantData: "1",
		},
		{
			name:     "non-existing key",
			key:      "b",
			wantData: "0",
		},
		{
			name:     "empty key",
			key:      "",
			wantData: "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := cmd.Execute([]string{tt.key}, store)
			if res.Data != tt.wantData {
				t.Errorf("Execute(%q) = %q; want %q", tt.key, res.Data, tt.wantData)
			}
		})
	}
}

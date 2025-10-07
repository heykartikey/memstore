package command

import (
	"testing"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

func TestGetCommand(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		isNil    bool
		wantData string
	}{
		{
			name:     "get_existing_key",
			key:      "a",
			wantData: "100",
			isNil:    false,
		},
		{
			name:     "get_non_existing_key",
			key:      "b",
			isNil:    true,
			wantData: "nil",
		},
	}

	store := store.NewStore()
	store.DB.Store("a", entities.Entry{Data: "100"})
	cmd := &getCommand{}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := cmd.Execute([]string{test.key}, store)

			if test.isNil && !res.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
			}

			if !test.isNil && res.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
			}

			if !test.isNil && res.Data != test.wantData {
				t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
			}
		})
	}
}

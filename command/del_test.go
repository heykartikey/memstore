package command

import (
	"testing"

	"github.com/heykartikey/memstore/entities"
	"github.com/heykartikey/memstore/store"
)

func TestDelCommand(t *testing.T) {
	store := store.NewStore()
	store.DB.Store("a", entities.Entry{Data: "b"})
	cmd := delCommand{}

	var tests = []struct {
		name     string
		key      string
		wantData string
		wantErr  bool
	}{
		{
			name:     "existing_key",
			key:      "a",
			wantData: "1",
			wantErr:  false,
		},
		{
			name:     "non-existing_key",
			key:      "b",
			wantData: "0",
			wantErr:  false,
		},
		{
			name:     "empty_key",
			key:      "",
			wantData: "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.key == "" {
				res := cmd.Execute([]string{}, store)
				if tt.wantErr && !res.IsError() {
					t.Errorf("Execute(%q) = %q; want %q", tt.key, res.Err.Error(), "malformed command")
				}
			} else {
				res := cmd.Execute([]string{tt.key}, store)
				if res.Data != tt.wantData {
					t.Errorf("Execute(%q) = %q; want %q", tt.key, res.Data, tt.wantData)
				}
			}
		})
	}
}

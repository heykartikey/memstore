package command

import (
	"testing"

	"github.com/heykartikey/memstore/store"
)

func TestTtlCommand(t *testing.T) {
	store := store.NewStore()
	setCmd := &setCommand{}

	setCmd.Execute([]string{"a", "100", "ex", "10"}, store)
	setCmd.Execute([]string{"b", "100"}, store)

	tests := []struct {
		name          string
		key           string
		isExpiring    bool
		expiryTimeout int
		wantData      string
		isNil         bool
	}{
		{
			name:          "expiring_key",
			key:           "a",
			isExpiring:    true,
			expiryTimeout: 10,
			wantData:      "not -1",
			isNil:         false,
		},
		{
			name:       "persisted_key",
			key:        "b",
			isExpiring: false,
			wantData:   "-1",
			isNil:      false,
		},
		{
			name:  "non_existing_key",
			key:   "c",
			isNil: true,
		},
	}

	cmd := &ttlCommand{}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := cmd.Execute([]string{test.key}, store)
			if !test.isNil {
				if test.isExpiring && res.Data == "-1" {
					t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
				}

				if !test.isExpiring && res.Data != "-1" {
					t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
				}
			}

			if test.isNil && !res.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
			}
		})
	}
}

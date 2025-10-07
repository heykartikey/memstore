package command

import (
	"testing"

	"github.com/heykartikey/memstore/store"
)

func TestPersistCommand(t *testing.T) {
	store := store.NewStore()
	setCommand{}.Execute([]string{"a", "100", "ex", "3"}, store)

	tests := []struct {
		name        string
		key         string
		wantData    string
		ttlWantData string
		isTtlNil    bool
	}{
		{
			name:        "persist_existing_key",
			key:         "a",
			wantData:    "1",
			ttlWantData: "-1",
			isTtlNil:    false,
		},
		{
			name:     "persist_non_existing_key",
			key:      "b",
			wantData: "0",
			isTtlNil: true,
		},
		{
			name:     "persist_expired_key",
			key:      "c",
			wantData: "0",
			isTtlNil: true,
		},
	}

	cmd := &persistCommand{}
	ttlCmd := &ttlCommand{}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := cmd.Execute([]string{test.key}, store)

			if res.Data != test.wantData {
				t.Errorf("Execute(%q) = %q; want %q", test.key, res.Data, test.wantData)
			}

			resTtl := ttlCmd.Execute([]string{test.key}, store)

			if test.isTtlNil && !resTtl.IsNil() {
				t.Errorf("Execute(%q) = %q; want %q", test.key, resTtl.Data, test.ttlWantData)
			}

			if !test.isTtlNil && resTtl.Data != test.ttlWantData {
				t.Errorf("Execute(%q) = %q; want %q", test.key, resTtl.Data, test.ttlWantData)
			}
		})
	}
}

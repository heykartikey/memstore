package command

import (
	"testing"

	"github.com/heykartikey/memstore/store"
)

func TestSetCommand(t *testing.T) {
	store := store.NewStore()

	cmd := &setCommand{}

	tests := []struct {
		args     []string
		wantData string
		isError  bool
		name     string
	}{
		{
			args:    []string{"a"},
			isError: true,
			name:    "malformed input",
		},
		{
			args:     []string{"a", "10"},
			isError:  false,
			name:     "set persisted key",
			wantData: "OK",
		},
		{
			args:     []string{"b", "10", "ex", "10"},
			isError:  false,
			name:     "set expiring key",
			wantData: "OK",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := cmd.Execute(test.args, store)

			if test.isError && !res.IsError() {
				t.Errorf("Should throw malformed command error")
			}

			if !test.isError && res.IsError() {
				t.Errorf("Expecting OK, but got error")
			}

			if !test.isError && res.Data != test.wantData {
				t.Errorf("Execute(%q) = %q; want %q", test.args, res.Data, test.wantData)
			}
		})
	}
}

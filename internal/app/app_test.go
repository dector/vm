package app_test

import (
	"bytes"
	"testing"

	"vm/internal/app"
	"vm/internal/backend"
)

type fakeBackend struct {
	name      string
	available bool
}

func (b fakeBackend) Name() string    { return b.name }
func (b fakeBackend) Available() bool { return b.available }

func TestInfo(t *testing.T) {
	for _, tc := range []struct {
		name   string
		incus  bool
		smolvm bool
		want   string
	}{
		{"both available", true, true, "Backends:\n+ incus\n+ smolvm\n"},
		{"only incus available", true, false, "Backends:\n+ incus\n- smolvm\n"},
		{"only smolvm available", false, true, "Backends:\n- incus\n+ smolvm\n"},
		{"neither available", false, false, "Backends:\n- incus\n- smolvm\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := app.New(app.Dependencies{
				Backends: []backend.VmBackend{
					fakeBackend{name: "incus", available: tc.incus},
					fakeBackend{name: "smolvm", available: tc.smolvm},
				},
			})
			var output bytes.Buffer
			cmd.Writer = &output

			if err := cmd.Run(t.Context(), []string{"vm", "info"}); err != nil {
				t.Fatalf("vm info: %v", err)
			}
			if got := output.String(); got != tc.want {
				t.Errorf("vm info output = %q, want %q", got, tc.want)
			}
		})
	}
}

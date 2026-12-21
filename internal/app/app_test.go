package app_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"vm/internal/app"
	"vm/internal/backend"
	"vm/internal/backend/fake"
)

type fakeBackend struct {
	name      string
	available bool
}

func (b fakeBackend) Name() string    { return b.name }
func (b fakeBackend) Available() bool { return b.available }
func (fakeBackend) List(context.Context) ([]backend.Instance, error) {
	return nil, errors.New("unexpected list call")
}

func TestDoctor(t *testing.T) {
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

			if err := cmd.Run(t.Context(), []string{"vm", "doctor"}); err != nil {
				t.Fatalf("vm doctor: %v", err)
			}
			if got := output.String(); got != tc.want {
				t.Errorf("vm doctor output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLs(t *testing.T) {
	cmd := app.New(app.Dependencies{
		Backends: []backend.VmBackend{
			fakeBackend{name: "unavailable"},
			fake.Backend{
				BackendName: "smolvm",
				Instances:   []backend.Instance{{Name: "sandbox", Kind: backend.KindVM, State: backend.StateStopped}},
			},
			fake.Backend{
				BackendName: "incus",
				Instances: []backend.Instance{
					{Name: "web", Kind: backend.KindContainer, State: backend.StateRunning},
					{Name: "dev-box", Kind: backend.KindVM, State: backend.StateRunning},
				},
			},
		},
	})
	var output bytes.Buffer
	cmd.Writer = &output

	if err := cmd.Run(t.Context(), []string{"vm", "ls"}); err != nil {
		t.Fatalf("vm ls: %v", err)
	}
	const want = `
Running · 2
├─ ● dev-box
│    incus · VM
└─ ● web
     incus · container

Stopped · 1
└─ ○ sandbox
     smolvm · VM

`
	if got := output.String(); got != want {
		t.Errorf("vm ls output = %q, want %q", got, want)
	}
}

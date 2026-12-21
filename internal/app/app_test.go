package app_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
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

func (fakeBackend) Info(context.Context, string) (backend.InstanceDetails, error) {
	return backend.InstanceDetails{}, errors.New("unexpected info call")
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
				Instances: []backend.InstanceDetails{
					{Instance: backend.Instance{Name: "sandbox", Kind: backend.KindVM, State: backend.StateStopped}},
				},
			},
			fake.Backend{
				BackendName: "incus",
				Instances: []backend.InstanceDetails{
					{Instance: backend.Instance{Name: "web", Kind: backend.KindContainer, State: backend.StateRunning}},
					{Instance: backend.Instance{Name: "dev-box", Kind: backend.KindVM, State: backend.StateRunning}},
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

func TestInfo(t *testing.T) {
	for _, tc := range []struct {
		name       string
		args       []string
		infoFails  bool
		wantOutput string
		wantError  string
	}{
		{name: "unique", args: []string{"web"}, wantOutput: "web · incus · container · Running\n\nCPU      —\nMemory   —\nStorage  —\n"},
		{name: "ambiguous", args: []string{"dev"}, wantError: `instance "dev" is ambiguous: try dev@incus or dev@smolvm`},
		{name: "qualified", args: []string{"dev@smolvm"}, wantOutput: "dev · smolvm · VM · Stopped\n\nCPU      —\nMemory   —\nStorage  —\n"},
		{name: "not found", args: []string{"missing"}, wantError: `instance "missing" not found`},
		{name: "not on selected backend", args: []string{"web@smolvm"}, wantError: `instance "web@smolvm" not found`},
		{name: "unknown backend", args: []string{"dev@other"}, wantError: `unknown backend "other"`},
		{name: "unavailable backend", args: []string{"dev@unavailable"}, wantError: `backend "unavailable" is unavailable`},
		{name: "no arguments", wantError: "usage: vm info <name>[@backend]"},
		{name: "extra argument", args: []string{"dev", "web"}, wantError: "usage: vm info <name>[@backend]"},
		{name: "empty machine name", args: []string{"@incus"}, wantError: "invalid instance name"},
		{name: "empty backend name", args: []string{"dev@"}, wantError: "invalid instance name"},
		{name: "multiple suffixes", args: []string{"dev@incus@smolvm"}, wantError: "invalid instance name"},
		{name: "lookup failure prevents confirming uniqueness", args: []string{"web"}, infoFails: true, wantError: "broken: unexpected info call"},
		{name: "qualified lookup skips other backends", args: []string{"web@incus"}, infoFails: true, wantOutput: "web · incus · container · Running\n\nCPU      —\nMemory   —\nStorage  —\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := app.New(app.Dependencies{
				Backends: []backend.VmBackend{
					fakeBackend{name: "unavailable"},
					fakeBackend{name: "broken", available: tc.infoFails},
					fake.Backend{
						BackendName: "smolvm",
						Instances: []backend.InstanceDetails{
							{Instance: backend.Instance{Name: "dev", Kind: backend.KindVM, State: backend.StateStopped}},
						},
					},
					fake.Backend{
						BackendName: "incus",
						Instances: []backend.InstanceDetails{
							{Instance: backend.Instance{Name: "dev", Kind: backend.KindVM, State: backend.StateRunning}},
							{Instance: backend.Instance{Name: "web", Kind: backend.KindContainer, State: backend.StateRunning}},
						},
					},
				},
			})
			var output bytes.Buffer
			cmd.Writer = &output

			err := cmd.Run(t.Context(), append([]string{"vm", "info"}, tc.args...))
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("vm info: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("vm info error = %v, want %q", err, tc.wantError)
			}
			if got := output.String(); got != tc.wantOutput {
				t.Errorf("vm info output = %q, want %q", got, tc.wantOutput)
			}
		})
	}
}

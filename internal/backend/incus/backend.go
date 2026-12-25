package incus

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"vm/internal/backend"
)

type Backend struct{}

var (
	_ backend.RootCommandBackend = Backend{}
	_ backend.ScriptBackend      = Backend{}
)

func (Backend) Name() string {
	return "incus"
}

func (b Backend) Available() bool {
	_, err := exec.LookPath(b.Name())
	return err == nil
}

func (b Backend) List(ctx context.Context) ([]backend.Instance, error) {
	out, err := backend.RunOutputCommand(exec.CommandContext(ctx, b.Name(), "list", "--format=json"))
	if err != nil {
		return nil, fmt.Errorf("list instances: %w", err)
	}

	var machines []struct {
		Name   string
		Type   string
		Status string
	}
	if err := json.Unmarshal(out, &machines); err != nil {
		return nil, fmt.Errorf("decode instance list: %w", err)
	}
	instances := make([]backend.Instance, 0, len(machines))
	for _, machine := range machines {
		kind := backend.Kind(machine.Type)
		if machine.Type == "virtual-machine" {
			kind = backend.KindVM
		}
		instances = append(instances, backend.Instance{
			Name:  machine.Name,
			Kind:  kind,
			State: backend.State(strings.ToLower(machine.Status)),
		})
	}
	return instances, nil
}

func (Backend) Exec(ctx context.Context, name string, terminal *backend.Terminal, args ...string) error {
	mode := "non-interactive"
	if terminal != nil {
		mode = "interactive"
	}
	cmd := exec.CommandContext(ctx, "incus", append([]string{"exec", "--mode=" + mode, name, "--"}, args...)...)
	return backend.RunExecCommand(cmd, terminal)
}

func (b Backend) CommandOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	flags := []string{"exec", "--mode=non-interactive", name, "--"}
	return backend.RunOutputCommand(exec.CommandContext(ctx, b.Name(), append(flags, args...)...))
}

func (b Backend) RunRootCommand(ctx context.Context, name string, stdout, stderr io.Writer, args ...string) error {
	flags := []string{"exec", "--mode=non-interactive", "--user=0", "--group=0", name, "--"}
	cmd := exec.CommandContext(ctx, b.Name(), append(flags, args...)...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}

func (b Backend) RunScript(ctx context.Context, name, user string, script io.Reader, stdout, stderr io.Writer) error {
	args := []string{"exec", "--mode=non-interactive", name, "--"}
	if user != "" {
		// Incus only accepts numeric IDs; runuser resolves the account and sets HOME in the guest.
		args = append(args, "runuser", "--user="+user, "--")
	}
	cmd := exec.CommandContext(ctx, b.Name(), append(args, "bash", "-s")...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = script, stdout, stderr
	return cmd.Run()
}

package incus

import (
	"context"
	"os/exec"

	"vm/internal/backend"
)

type Backend struct{}

func (Backend) Name() string {
	return "incus"
}

func (b Backend) Available() bool {
	_, err := exec.LookPath(b.Name())
	return err == nil
}

func (Backend) List(context.Context) ([]backend.Instance, error) {
	return nil, backend.ErrListNotImplemented
}

func (Backend) Exec(ctx context.Context, name string, terminal *backend.Terminal, args ...string) error {
	mode := "non-interactive"
	if terminal != nil {
		mode = "interactive"
	}
	cmd := exec.CommandContext(ctx, "incus", append([]string{"exec", "--mode=" + mode, name, "--"}, args...)...)
	return backend.RunExecCommand(cmd, terminal)
}

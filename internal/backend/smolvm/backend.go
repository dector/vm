package smolvm

import (
	"context"
	"os/exec"

	"vm/internal/backend"
)

type Backend struct{}

func (Backend) Name() string {
	return "smolvm"
}

func (b Backend) Available() bool {
	_, err := exec.LookPath(b.Name())
	return err == nil
}

func (Backend) List(context.Context) ([]backend.Instance, error) {
	return nil, backend.ErrListNotImplemented
}

func (Backend) Exec(ctx context.Context, name string, terminal *backend.Terminal, args ...string) error {
	flags := []string{"machine", "exec", "--name=" + name}
	if terminal != nil {
		flags = append(flags, "-i", "-t")
	}
	flags = append(flags, "--")
	cmd := exec.CommandContext(ctx, "smolvm", append(flags, args...)...)
	return backend.RunExecCommand(cmd, terminal)
}

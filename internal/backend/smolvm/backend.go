package smolvm

import (
	"context"
	"io"
	"os/exec"

	"vm/internal/backend"
)

type Backend struct{}

var (
	_ backend.RootCommandBackend = Backend{}
	_ backend.ScriptBackend      = Backend{}
)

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

func (b Backend) CommandOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	flags := []string{"machine", "exec", "--name=" + name, "--"}
	return backend.RunOutputCommand(exec.CommandContext(ctx, b.Name(), append(flags, args...)...))
}

func (b Backend) RunRootCommand(ctx context.Context, name string, stdout, stderr io.Writer, args ...string) error {
	flags := []string{"machine", "exec", "--name=" + name, "--user=0:0", "--"}
	cmd := exec.CommandContext(ctx, b.Name(), append(flags, args...)...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}

func (b Backend) RunScript(ctx context.Context, name, user string, script io.Reader, stdout, stderr io.Writer) error {
	args := []string{"machine", "exec", "--name=" + name, "-i"}
	if user != "" {
		args = append(args, "--user="+user)
	}
	cmd := exec.CommandContext(ctx, b.Name(), append(args, "--", "bash", "-s")...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = script, stdout, stderr
	return cmd.Run()
}

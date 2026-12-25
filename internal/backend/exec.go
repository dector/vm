package backend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"vm/internal/progress"
)

// ExecBackend runs commands inside a running instance. A non-nil terminal
// requests an interactive session; otherwise output is captured for errors.
type ExecBackend interface {
	VmBackend
	Exec(ctx context.Context, name string, terminal *Terminal, args ...string) error
}

// OutputBackend captures stdout from a guest command without allocating a terminal.
type OutputBackend interface {
	VmBackend
	CommandOutput(ctx context.Context, name string, args ...string) ([]byte, error)
}

// RootCommandBackend runs a non-interactive command as root inside the guest.
type RootCommandBackend interface {
	OutputBackend
	RunRootCommand(ctx context.Context, name string, stdout, stderr io.Writer, args ...string) error
}

// ScriptBackend runs a Bash script from stdin without allocating a terminal.
// An empty user selects the same backend default as Exec.
type ScriptBackend interface {
	VmBackend
	RunScript(ctx context.Context, name, user string, script io.Reader, stdout, stderr io.Writer) error
}

type Terminal struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// RunMutationCommand streams native diagnostics only when explicitly requested.
func RunMutationCommand(ctx context.Context, cmd *exec.Cmd) error {
	if out := progress.NativeOutput(ctx); out != nil {
		cmd.Stdout, cmd.Stderr = out, out
		return cmd.Run()
	}
	return RunExecCommand(cmd, nil)
}

func RunExecCommand(cmd *exec.Cmd, terminal *Terminal) error {
	if terminal != nil {
		cmd.Stdin = terminal.Stdin
		cmd.Stdout = terminal.Stdout
		cmd.Stderr = terminal.Stderr
		return cmd.Run()
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		if msg := strings.TrimSpace(string(output)); msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
	}
	return err
}

func RunOutputCommand(cmd *exec.Cmd) ([]byte, error) {
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if msg := strings.TrimSpace(string(exit.Stderr)); msg != "" {
			return out, fmt.Errorf("%w: %s", err, msg)
		}
	}
	return out, err
}

package backend

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// ExecBackend runs commands inside a running instance. A non-nil terminal
// requests an interactive session; otherwise output is captured for errors.
type ExecBackend interface {
	VmBackend
	Exec(ctx context.Context, name string, terminal *Terminal, args ...string) error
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

package shell

import (
	"context"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/info"
	"vm/internal/progress"
)

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "shell",
		Usage:     "Open an interactive shell in a running VM or container",
		ArgsUsage: "<name>[@backend]",
		Action:    func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 1 {
		return errors.New("usage: vm shell <name>[@backend]")
	}
	target := cmd.Args().First()
	instance, err := info.Lookup(ctx, backends, target)
	if err != nil {
		return err
	}
	if instance.State == backend.StateStopped {
		return fmt.Errorf("instance %q is stopped; start it first", target)
	}
	if instance.State != backend.StateRunning {
		return fmt.Errorf("instance %q must be running to open a shell", target)
	}
	b, ok := instance.Backend.(backend.ExecBackend)
	if !ok {
		return fmt.Errorf("backend %q does not support shell sessions", instance.Backend.Name())
	}

	// Probe each shell directly so even a guest without sh can use bash.
	var failures []error
	for _, shell := range []string{"bash", "sh"} {
		done := progress.Slow(ctx, "Connecting to "+target)
		err := b.Exec(ctx, instance.Name, nil, shell, "-c", ":")
		done()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", shell, err))
			continue
		}

		terminal := &backend.Terminal{Stdin: cmd.Reader, Stdout: cmd.Writer, Stderr: cmd.ErrWriter}
		return b.Exec(ctx, instance.Name, terminal, shell, "-i")
	}
	return fmt.Errorf("could not run bash or sh in %q: %w", target, errors.Join(failures...))
}

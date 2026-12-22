package lifecycle

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/info"
)

func NewUp(backends []backend.VmBackend) *cli.Command {
	return newCommand(backends, "up", "Start an existing VM or container", backend.LifecycleBackend.Start)
}

func NewDown(backends []backend.VmBackend) *cli.Command {
	return newCommand(backends, "down", "Stop a VM or container", backend.LifecycleBackend.Stop)
}

func newCommand(backends []backend.VmBackend, name, usage string, change func(backend.LifecycleBackend, context.Context, string) error) *cli.Command {
	const argsUsage = "<name>[@backend]"
	return &cli.Command{
		Name:      name,
		Usage:     usage,
		ArgsUsage: argsUsage,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return fmt.Errorf("usage: vm %s %s", name, argsUsage)
			}
			instance, err := info.Lookup(ctx, backends, cmd.Args().First())
			if err != nil {
				return err
			}
			b, ok := instance.Backend.(backend.LifecycleBackend)
			if !ok {
				return fmt.Errorf("backend %q does not support vm %s", instance.Backend.Name(), name)
			}
			return change(b, ctx, instance.Name)
		},
	}
}

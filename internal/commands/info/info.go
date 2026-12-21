package info

import (
	"context"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/info"
)

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "info",
		Usage:     "Show details for a VM or container",
		ArgsUsage: "<name>[@backend]",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return errors.New("usage: vm info <name>[@backend]")
			}
			details, err := info.Lookup(ctx, backends, cmd.Args().First())
			if err != nil {
				return err
			}
			state := string(details.State)
			if details.State == backend.StateUnknown {
				state = "unknown"
			}
			_, err = fmt.Fprintf(cmd.Writer, "Name: %s\nBackend: %s\nKind: %s\nState: %s\n",
				details.Name, details.Backend, details.Kind, state)
			return err
		},
	}
}

package info

import (
	"context"
	"errors"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/info"
)

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "info",
		Usage:     "Show details for a VM or container",
		ArgsUsage: "<name>[@backend]",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "raw",
				Usage: "Print backend JSON instead of the summary (may contain sensitive configuration)",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return errors.New("usage: vm info <name>[@backend]")
			}
			details, err := info.Lookup(ctx, backends, cmd.Args().First())
			if err != nil {
				return err
			}
			if cmd.Bool("raw") {
				if len(details.RawJSON) == 0 {
					return errors.New("backend did not provide raw JSON")
				}
				_, err := cmd.Writer.Write(details.RawJSON)
				return err
			}
			return render(cmd.Writer, details)
		},
	}
}

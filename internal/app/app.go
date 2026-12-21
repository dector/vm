package app

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func New() *cli.Command {
	return &cli.Command{
		Name: "vm",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "version", Usage: "Print the version"},
		},
		Commands: []*cli.Command{
			{Name: "version", Usage: "Print the version", Action: printVersion},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Bool("version") {
				return printVersion(ctx, cmd)
			}
			_, err := fmt.Fprintln(cmd.Writer, "OK")
			return err
		},
	}
}

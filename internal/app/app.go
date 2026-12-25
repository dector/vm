package app

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/commands/create"
	"vm/internal/commands/doctor"
	"vm/internal/commands/info"
	"vm/internal/commands/lifecycle"
	"vm/internal/commands/ls"
	"vm/internal/commands/mount"
	"vm/internal/commands/shell"
	"vm/internal/commands/use"
)

type Dependencies struct {
	Backends []backend.VmBackend
}

func New(deps Dependencies) *cli.Command {
	return &cli.Command{
		Name: "vm",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "version", Usage: "Print the version"},
		},
		Commands: []*cli.Command{
			{Name: "version", Usage: "Print the version", Action: printVersion},
			doctor.New(deps.Backends),
			info.New(deps.Backends),
			ls.New(deps.Backends),
			mount.New(deps.Backends),
			shell.New(deps.Backends),
			create.New(deps.Backends),
			lifecycle.NewUp(deps.Backends),
			lifecycle.NewDown(deps.Backends),
			use.New(deps.Backends),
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

package app

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/commands/info"
)

func New() *cli.Command {
	return &cli.Command{
		Name: "vm",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "version", Usage: "Print the version"},
		},
		Commands: []*cli.Command{
			{Name: "version", Usage: "Print the version", Action: printVersion},
			{Name: "info", Usage: "Show backend availability", Action: printInfo},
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

func printInfo(_ context.Context, cmd *cli.Command) error {
	result := info.Check()
	_, err := fmt.Fprintf(cmd.Writer, "Backends:\n%s incus\n%s smolvm\n",
		installationMarker(result.Incus.IsInstalled), installationMarker(result.SmolVM.IsInstalled))
	return err
}

func installationMarker(isInstalled bool) string {
	if isInstalled {
		return "+"
	}
	return "-"
}

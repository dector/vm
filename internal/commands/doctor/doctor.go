package doctor

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
)

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:  "doctor",
		Usage: "Show backend availability",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if _, err := fmt.Fprintln(cmd.Writer, "Backends:"); err != nil {
				return err
			}
			for _, b := range backends {
				marker := "-"
				if b.Available() {
					marker = "+"
				}
				if _, err := fmt.Fprintf(cmd.Writer, "%s %s\n", marker, b.Name()); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

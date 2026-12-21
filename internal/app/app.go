package app

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func New() *cli.Command {
	return &cli.Command{
		Name: "vm",
		Action: func(_ context.Context, cmd *cli.Command) error {
			_, err := fmt.Fprintln(cmd.Writer, "OK")
			return err
		},
	}
}

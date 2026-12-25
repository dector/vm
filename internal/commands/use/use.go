package use

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"vm/internal/ability"
	"vm/internal/backend"
	"vm/internal/info"
)

const argsUsage = "<name>[@backend] +<ability>"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "use",
		Usage:     "Apply an ability to a VM or container",
		ArgsUsage: argsUsage,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "user", Usage: "Run installer scripts as this guest user (default: same as vm shell); system packages use guest root"},
			&cli.BoolFlag{Name: "restart", Usage: "Allow stopping and restarting a running VM if the ability requires it"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 2 {
		return fmt.Errorf("usage: vm use [--user <user>] [--restart] %s", argsUsage)
	}
	target, selection := cmd.Args().First(), cmd.Args().Get(1)
	name, ok := strings.CutPrefix(selection, "+")
	if !ok || name == "" {
		return fmt.Errorf("expected +<ability>, got %q", selection)
	}
	user := cmd.String("user")
	if cmd.IsSet("user") && strings.TrimSpace(user) == "" {
		return errors.New("--user requires a non-empty guest user")
	}

	catalog, err := ability.LoadCatalog()
	if err != nil {
		return err
	}
	selected, ok := catalog.Abilities[name]
	if !ok {
		return fmt.Errorf("unknown ability %q", name)
	}

	instance, err := info.Lookup(ctx, backends, target)
	if err != nil {
		return err
	}
	if selected.ShareGPU {
		if err := catalog.CheckBackend(instance.Backend, selected); err != nil {
			return err
		}
		return applyGPU(ctx, catalog, selected, instance, user, cmd.Bool("restart"), cmd.Writer, cmd.ErrWriter)
	}
	if instance.State != backend.StateRunning {
		return fmt.Errorf("instance %q must be running to apply an ability", target)
	}

	return catalog.Apply(ctx, instance.Backend, instance.Name, user, selected, cmd.Writer, cmd.ErrWriter)
}

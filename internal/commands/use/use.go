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
	"vm/internal/progress"
)

const argsUsage = "<name>[@backend] +<ability>"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:        "use",
		Usage:       "Apply an ability to a VM or container",
		Description: "Use +ai on a running SmolVM to install pwk and global agent instructions, and configure pwkd interactively for boot.",
		ArgsUsage:   argsUsage,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "user", Usage: "Run installer scripts as this guest user (default: same as vm shell); system packages use guest root"},
			&cli.BoolFlag{Name: "restart", Usage: "Allow stopping and restarting a running VM if an ability needs it"},
			&cli.BoolFlag{Name: "install-optional", Usage: "Install optional ability dependencies"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 2 {
		return fmt.Errorf("usage: vm use [--user <user>] [--restart] [--install-optional] %s", argsUsage)
	}
	target, requested := cmd.Args().First(), cmd.Args().Get(1)
	name, ok := strings.CutPrefix(requested, "+")
	if !ok || name == "" {
		return fmt.Errorf("expected +<ability>, got %q", requested)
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
	// Interactive abilities are only available via vm use, not during creation.
	if !ok && name != "ai" {
		return fmt.Errorf("unknown ability %q", name)
	}

	instance, err := info.Lookup(ctx, backends, target)
	if err != nil {
		return err
	}
	if !selected.ShareGPU && instance.State != backend.StateRunning {
		return fmt.Errorf("instance %q must be running to apply an ability", target)
	}

	if name == "ai" {
		return applyAI(ctx, cmd, instance)
	}

	selection := ability.Selection{Catalog: catalog, Roots: []string{name}, InstallOptional: cmd.Bool("install-optional")}
	check := func(a ability.Ability) error { return catalog.CheckBackend(instance.Backend, a) }
	appliedGPU := false
	return selection.Run(ctx, check, func(a ability.Ability) error {
		if a.ShareGPU {
			if appliedGPU {
				done := progress.Slow(ctx, "Checking GPU configuration")
				details, err := instance.Backend.Info(ctx, instance.Name)
				done()
				if err != nil {
					return err
				}
				instance.InstanceDetails = details
			}
			appliedGPU = true
			return applyGPU(ctx, catalog, a, instance, user, cmd.Bool("restart"), cmd.Writer, cmd.ErrWriter)
		}
		apply := func() error {
			return catalog.Apply(ctx, instance.Backend, instance.Name, user, a, cmd.Writer, cmd.ErrWriter)
		}
		if instance.State == backend.StateRunning {
			return apply()
		}
		return applyOnStoppedVM(ctx, instance, apply)
	}, cmd.ErrWriter)
}

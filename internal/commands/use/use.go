package use

import (
	"bytes"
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
		Usage:     "Apply an ability to a running VM or container",
		ArgsUsage: argsUsage,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "user", Usage: "Run the recipe as this guest user (default: same as vm shell)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 2 {
		return fmt.Errorf("usage: vm use [--user <user>] %s", argsUsage)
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
	if instance.State != backend.StateRunning {
		return fmt.Errorf("instance %q must be running to apply an ability", target)
	}
	b, ok := instance.Backend.(backend.ScriptBackend)
	if !ok {
		return fmt.Errorf("backend %q does not support running ability scripts", instance.Backend.Name())
	}

	for _, recipeName := range selected.RecipeNames {
		for _, step := range catalog.Recipes[recipeName].Steps {
			if step.Kind != ability.StepCurlBash {
				return fmt.Errorf("recipe %q: unsupported step %q", recipeName, step.Kind)
			}
			script, err := ability.ResolveScript(ctx, step.Source)
			if err != nil {
				return fmt.Errorf("recipe %q: %w", recipeName, err)
			}
			if err := b.RunScript(ctx, instance.Name, user, bytes.NewReader(script), cmd.Writer, cmd.ErrWriter); err != nil {
				return fmt.Errorf("recipe %q on %q: %w", recipeName, target, err)
			}
		}
	}
	return nil
}

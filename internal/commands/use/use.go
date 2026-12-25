package use

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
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
			&cli.StringFlag{Name: "user", Usage: "Run installer scripts as this guest user (default: same as vm shell); system packages use guest root"},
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

	for _, recipeName := range selected.RecipeNames {
		for _, step := range catalog.Recipes[recipeName].Steps {
			if err := runStep(ctx, instance.Backend, instance.Name, user, step, cmd.Writer, cmd.ErrWriter); err != nil {
				return fmt.Errorf("recipe %q on %q: %w", recipeName, target, err)
			}
		}
	}
	return nil
}

func runStep(ctx context.Context, b backend.VmBackend, name, user string, step ability.Step, stdout, stderr io.Writer) error {
	switch step.Kind {
	case ability.StepInstall:
		root, ok := b.(backend.RootCommandBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support installing system packages", b.Name())
		}
		return ability.InstallPackages(ctx, root, name, step.Packages, stdout, stderr)
	case ability.StepCurlBash:
		runner, ok := b.(backend.ScriptBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support running ability scripts", b.Name())
		}
		script, err := ability.ResolveScript(ctx, step.Source)
		if err != nil {
			return err
		}
		return runner.RunScript(ctx, name, user, bytes.NewReader(script), stdout, stderr)
	default:
		return fmt.Errorf("unsupported step %q", step.Kind)
	}
}

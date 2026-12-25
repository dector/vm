package ability

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"vm/internal/backend"
)

// CheckBackend checks that the backend can run every step before provisioning.
func (c Catalog) CheckBackend(b backend.VmBackend, selected Ability) error {
	for _, recipeName := range selected.RecipeNames {
		for _, step := range c.Recipes[recipeName].Steps {
			switch step.Kind {
			case StepInstall:
				if _, ok := b.(backend.RootCommandBackend); !ok {
					return fmt.Errorf("backend %q does not support installing system packages", b.Name())
				}
			case StepCurlBash:
				if _, ok := b.(backend.ScriptBackend); !ok {
					return fmt.Errorf("backend %q does not support running ability scripts", b.Name())
				}
			}
		}
	}
	return nil
}

// Apply runs an ability's recipes in order on a running guest.
func (c Catalog) Apply(ctx context.Context, b backend.VmBackend, name, user string, selected Ability, stdout, stderr io.Writer) error {
	for _, recipeName := range selected.RecipeNames {
		for _, step := range c.Recipes[recipeName].Steps {
			if err := runStep(ctx, b, name, user, step, stdout, stderr); err != nil {
				return fmt.Errorf("recipe %q on %q: %w", recipeName, name+"@"+b.Name(), err)
			}
		}
	}
	return nil
}

func runStep(ctx context.Context, b backend.VmBackend, name, user string, step Step, stdout, stderr io.Writer) error {
	switch step.Kind {
	case StepInstall:
		root, ok := b.(backend.RootCommandBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support installing system packages", b.Name())
		}
		return InstallPackages(ctx, root, name, step.Packages, stdout, stderr)
	case StepCurlBash:
		runner, ok := b.(backend.ScriptBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support running ability scripts", b.Name())
		}
		script, err := ResolveScript(ctx, step.Source)
		if err != nil {
			return err
		}
		return runner.RunScript(ctx, name, user, bytes.NewReader(script), stdout, stderr)
	default:
		return fmt.Errorf("unsupported step %q", step.Kind)
	}
}

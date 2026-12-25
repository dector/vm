package ability

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"vm/internal/backend"
	"vm/internal/progress"
)

// CheckBackend checks that the backend can run every step before provisioning.
func (c Catalog) CheckBackend(b backend.VmBackend, selected Ability) error {
	if selected.ShareGPU {
		if _, ok := b.(backend.GPUBackend); !ok {
			return fmt.Errorf("backend %q does not support shared GPU acceleration", b.Name())
		}
	}
	for _, recipeName := range selected.RecipeNames {
		for _, step := range c.Recipes[recipeName].Steps {
			switch step.Kind {
			case StepInstall:
				if _, ok := b.(backend.RootCommandBackend); !ok {
					return fmt.Errorf("backend %q does not support installing system packages", b.Name())
				}
			case StepCurlBash, StepOirInstall:
				if _, ok := b.(backend.ScriptBackend); !ok {
					return fmt.Errorf("backend %q does not support running ability scripts", b.Name())
				}
			}
		}
	}
	return nil
}

// Apply runs the guest part of an ability on a running instance.
func (c Catalog) Apply(ctx context.Context, b backend.VmBackend, name, user string, selected Ability, stdout, stderr io.Writer) error {
	progress.Note(ctx, "Applying +"+selected.Name)
	if selected.ShareGPU {
		gpu, ok := b.(backend.GPUBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support shared GPU acceleration", b.Name())
		}
		if err := provisionGPU(ctx, gpu, name, stdout, stderr); err != nil {
			return err
		}
	}
	for _, recipeName := range selected.RecipeNames {
		for _, step := range c.Recipes[recipeName].Steps {
			if err := runStep(ctx, b, name, user, step, stdout, stderr); err != nil {
				return fmt.Errorf("recipe %q on %q: %w", recipeName, name+"@"+b.Name(), err)
			}
		}
	}
	return nil
}

// WaitForGuest waits for command execution to be ready after boot.
func WaitForGuest(ctx context.Context, b backend.OutputBackend, name string) error {
	return progress.Run(ctx, "Waiting for guest to become ready", func() error {
		return waitForGuest(ctx, b, name)
	})
}

func waitForGuest(ctx context.Context, b backend.OutputBackend, name string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		_, err := b.CommandOutput(ctx, name, "sh", "-c", ":")
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("guest did not become ready: %w", errors.Join(ctx.Err(), err))
		case <-ticker.C:
		}
	}
}

func runStep(ctx context.Context, b backend.VmBackend, name, user string, step Step, stdout, stderr io.Writer) error {
	switch step.Kind {
	case StepInstall:
		root, ok := b.(backend.RootCommandBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support installing system packages", b.Name())
		}
		return InstallPackages(ctx, root, name, step.Packages, stdout, stderr)
	case StepCurlBash, StepOirInstall:
		runner, ok := b.(backend.ScriptBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support running ability scripts", b.Name())
		}
		if step.Kind == StepOirInstall {
			progress.Note(ctx, "Installing "+step.OirTool+" with Oir")
			return runner.RunScript(ctx, name, user, strings.NewReader(oirInstallScript(step.OirTool)), stdout, stderr)
		}
		script, err := progress.Value(ctx, "Downloading installer", func() ([]byte, error) {
			return ResolveScript(ctx, step.Source)
		})
		if err != nil {
			return err
		}
		progress.Note(ctx, "Running installer")
		return runner.RunScript(ctx, name, user, bytes.NewReader(script), stdout, stderr)
	default:
		return fmt.Errorf("unsupported step %q", step.Kind)
	}
}

func oirInstallScript(tool string) string {
	// Non-interactive shells may not have Oir's default install directory in PATH.
	const script = `oir=$(type -P oir) || oir=${HOME:+"$HOME/.local/bin/oir"}
if [[ ! -x "$oir" ]]; then
    echo 'Oir not found for this guest user. Apply +seed for the same user or install Oir manually, then retry.' >&2
    exit 127
fi
exec "$oir" i '%s'
`
	return fmt.Sprintf(script, strings.ReplaceAll(tool, "'", `'\''`))
}

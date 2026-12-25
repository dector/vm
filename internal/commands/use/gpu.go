package use

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"vm/internal/ability"
	"vm/internal/backend"
	"vm/internal/info"
	"vm/internal/progress"
)

func applyGPU(ctx context.Context, catalog ability.Catalog, selected ability.Ability, instance info.Details, user string, restart bool, stdout, stderr io.Writer) (err error) {
	b := instance.Backend.(backend.GPUBackend)
	name := instance.Name
	target := name + "@" + b.Name()
	if instance.Kind != backend.KindVM {
		return fmt.Errorf("shared GPU acceleration is supported only on VMs")
	}
	running := instance.State == backend.StateRunning
	if !running && !isStopped(instance.State) {
		return fmt.Errorf("%s is %s; GPU setup requires a running or stopped VM", target, instance.State)
	}
	if instance.GPUEnabled == nil {
		return fmt.Errorf("backend %q did not report shared GPU configuration", b.Name())
	}
	configured := *instance.GPUEnabled
	if !configured {
		if running && !restart {
			return fmt.Errorf("enabling GPU on running VM %s requires --restart, or stop it first", target)
		}
		if err := ability.CheckGPU(ctx, b); err != nil {
			return fmt.Errorf("GPU preflight: %w", err)
		}
	}
	defer func() {
		if configured && err != nil {
			err = fmt.Errorf("GPU is configured on %s but setup did not finish: %w", target, err)
		}
	}()

	boot := !running || !configured
	if running && !configured {
		// Attempt restoration even if Stop returns an error after taking effect.
		defer func() { err = errors.Join(err, restorePower(ctx, b, name, true)) }()
		if err := backend.Stop(ctx, b, name); err != nil {
			return fmt.Errorf("stop VM for GPU setup: %w", err)
		}
	}
	if !configured {
		if err := ability.ConfigureGPU(ctx, b, name); err != nil {
			return err
		}
		configured = true
	}
	if boot {
		if !running {
			// Only restore stopped state after we attempt to start it ourselves.
			defer func() { err = errors.Join(err, restorePower(ctx, b, name, false)) }()
		}
		if err := backend.Start(ctx, b, name); err != nil {
			return fmt.Errorf("start VM for GPU setup: %w", err)
		}
		if err := ability.WaitForGuest(ctx, b, name); err != nil {
			return err
		}
	}
	return catalog.Apply(ctx, b, name, user, selected, stdout, stderr)
}

// A stopped VM is accepted by the GPU flow. Guest-only dependencies of
// that flow also need a temporary boot, without changing its final state.
func applyOnStoppedVM(ctx context.Context, instance info.Details, apply func() error) (err error) {
	b, ok := instance.Backend.(backend.GPUBackend)
	if !ok || instance.Kind != backend.KindVM || !isStopped(instance.State) {
		return fmt.Errorf("instance %q must be running to apply an ability", instance.Name)
	}
	defer func() { err = errors.Join(err, restorePower(ctx, b, instance.Name, false)) }()
	if err := backend.Start(ctx, b, instance.Name); err != nil {
		return fmt.Errorf("start VM for guest ability: %w", err)
	}
	if err := ability.WaitForGuest(ctx, b, instance.Name); err != nil {
		return err
	}
	return apply()
}

func restorePower(ctx context.Context, b backend.LifecycleBackend, name string, running bool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	done := progress.Slow(ctx, "Checking power state of "+name)
	instance, err := b.Info(ctx, name)
	done()
	if err != nil {
		return fmt.Errorf("check VM power state after GPU setup: %w", err)
	}
	switch {
	case running && isStopped(instance.State):
		if err := backend.Start(ctx, b, name); err != nil {
			return fmt.Errorf("restore running VM: %w", err)
		}
	case !running && instance.State == backend.StateRunning:
		if err := backend.Stop(ctx, b, name); err != nil {
			return fmt.Errorf("restore stopped VM: %w", err)
		}
	case !isStopped(instance.State) && instance.State != backend.StateRunning:
		return fmt.Errorf("could not restore VM power state: %q is %s", name, instance.State)
	}
	return nil
}

func isStopped(state backend.State) bool {
	return state == backend.StateStopped || state == backend.StateCreated
}

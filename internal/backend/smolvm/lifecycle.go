package smolvm

import (
	"context"
	"fmt"
	"os/exec"

	"vm/internal/backend"
)

var _ backend.LifecycleBackend = Backend{}

func (b Backend) Start(ctx context.Context, name string) error {
	return b.changeState(ctx, name, "start", backend.StateRunning)
}

func (b Backend) Stop(ctx context.Context, name string) error {
	return b.changeState(ctx, name, "stop", backend.StateStopped)
}

func (b Backend) changeState(ctx context.Context, name, action string, desired backend.State) error {
	instance, err := b.Info(ctx, name)
	if err != nil {
		return err
	}
	if instance.State == desired {
		return nil
	}

	cmd := exec.CommandContext(ctx, b.Name(), "machine", action, "--name="+instance.Name)
	if err := backend.RunMutationCommand(ctx, cmd); err != nil {
		return fmt.Errorf("smolvm machine %s %q: %w", action, instance.Name, err)
	}
	return nil
}

package smolvm

import (
	"context"
	"fmt"
	"os/exec"

	"vm/internal/backend"
)

var _ backend.DestroyBackend = Backend{}

func (b Backend) Destroy(ctx context.Context, expected backend.InstanceDetails) error {
	current, err := b.Info(ctx, expected.Name)
	if err != nil {
		return err
	}
	if !current.CreatedAt.Equal(expected.CreatedAt) {
		return fmt.Errorf("cannot destroy %q: VM changed since lookup", expected.Name+"@"+b.Name())
	}
	if err := backend.CheckDestroy(current.Instance, b.Name()); err != nil {
		return err
	}

	// SmolVM has no atomic stopped-only delete. Its --force skips the native
	// prompt and permits deletion with a kernel-held process. Never cascade.
	cmd := exec.CommandContext(ctx, b.Name(), "machine", "delete", "--force", "--name="+current.Name)
	if err := backend.RunMutationCommand(ctx, cmd); err != nil {
		return fmt.Errorf("smolvm machine delete %q: %w", current.Name, err)
	}
	return nil
}

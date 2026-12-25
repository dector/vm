package incus

import (
	"context"
	"fmt"
	"os/exec"

	"vm/internal/backend"
	"vm/internal/blueprint"
)

var _ backend.CreationBackend = Backend{}

func (b Backend) Create(ctx context.Context, name, image string) error {
	if image == "" {
		var err error
		image, err = blueprint.DefaultImage(b.Name())
		if err != nil {
			return err
		}
	}
	cmd := exec.CommandContext(ctx, b.Name(), "init", "--vm", "--", image, name)
	if err := backend.RunExecCommand(cmd, nil); err != nil {
		return fmt.Errorf("incus init %q: %w", name, err)
	}
	return nil
}

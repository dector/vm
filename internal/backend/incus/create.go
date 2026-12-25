package incus

import (
	"context"
	"fmt"
	"os/exec"

	"vm/internal/backend"
)

var _ backend.CreationBackend = Backend{}

var createDefaults = backend.CreateDefaults{Image: "images:fedora/45"}

func (b Backend) Create(ctx context.Context, name, image string) error {
	if image == "" {
		image = createDefaults.Image
	}
	cmd := exec.CommandContext(ctx, b.Name(), "init", "--vm", "--", image, name)
	if err := backend.RunExecCommand(cmd, nil); err != nil {
		return fmt.Errorf("incus init %q: %w", name, err)
	}
	return nil
}

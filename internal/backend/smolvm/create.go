package smolvm

import (
	"context"
	"fmt"
	"os/exec"

	"vm/internal/backend"
)

var _ backend.CreationBackend = Backend{}

var createDefaults = backend.CreateDefaults{Image: "registry.fedoraproject.org/fedora-minimal:45"}

func (b Backend) Create(ctx context.Context, name, image string) error {
	if image == "" {
		image = createDefaults.Image
	}
	cmd := exec.CommandContext(ctx, b.Name(), "machine", "create", "--name="+name, "--image="+image)
	if err := backend.RunExecCommand(cmd, nil); err != nil {
		return fmt.Errorf("smolvm machine create %q: %w", name, err)
	}
	return nil
}

package smolvm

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
	// virtio-net forwards DNS from the host, so local resolvers can serve split DNS.
	cmd := exec.CommandContext(ctx, b.Name(), "machine", "create", "--name="+name, "--image="+image, "--net", "--net-backend", "virtio-net")
	if err := backend.RunMutationCommand(ctx, cmd); err != nil {
		return fmt.Errorf("smolvm machine create %q: %w", name, err)
	}
	return nil
}

package smolvm

import (
	"context"
	_ "embed"
	"fmt"
	"os/exec"

	"vm/internal/backend"
	"vm/internal/blueprint"
)

//go:embed boot.sh
var bootScript string

// First-start init provisions the persistent guest filesystem before the
// workload starts. Refuse to adopt a pre-existing directory of root hooks.
const initBoot = `set -eu
umask 022
mkdir /etc/vm
mkdir /etc/vm/boot.d
printf '1\n' > /etc/vm/boot.version`

var _ backend.CreationBackend = Backend{}

func (b Backend) Create(ctx context.Context, name string, opts backend.CreateOptions) error {
	image := opts.Image
	if image == "" {
		var err error
		image, err = blueprint.DefaultImage(b.Name())
		if err != nil {
			return err
		}
	}
	// virtio-net forwards DNS from the host, so local resolvers can serve split DNS.
	args := []string{"machine", "create", "--name=" + name, "--image=" + image, "--net", "--net-backend", "virtio-net"}
	if !opts.NoBoot {
		args = append(args, "--init", initBoot, "--user=0:0", "--", "/bin/sh", "-c", bootScript)
	}
	cmd := exec.CommandContext(ctx, b.Name(), args...)
	if err := backend.RunMutationCommand(ctx, cmd); err != nil {
		return fmt.Errorf("smolvm machine create %q: %w", name, err)
	}
	return nil
}

package smolvm

import (
	"context"
	"os/exec"

	"vm/internal/backend"
)

var _ backend.MountBackend = Backend{}

func (b Backend) Mount(ctx context.Context, name, hostDir, guestDir string) error {
	cmd := exec.CommandContext(ctx, b.Name(), "machine", "mount", "add", "--name="+name, "--volume="+hostDir+":"+guestDir)
	return backend.RunMutationCommand(ctx, cmd)
}

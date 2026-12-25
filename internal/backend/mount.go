package backend

import "context"

// MountBackend shares host directories with running VMs until they stop.
type MountBackend interface {
	VmBackend
	Mount(ctx context.Context, name, hostDir, guestDir string) error
}

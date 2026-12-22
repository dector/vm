package backend

import "context"

// LifecycleBackend starts and stops existing instances by name.
type LifecycleBackend interface {
	VmBackend
	// Start succeeds without changing an already running instance.
	Start(ctx context.Context, name string) error
	// Stop uses the backend's normal stop behavior and succeeds if already stopped.
	Stop(ctx context.Context, name string) error
}

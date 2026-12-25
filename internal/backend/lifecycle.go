package backend

import (
	"context"

	"vm/internal/progress"
)

// LifecycleBackend starts and stops existing instances by name.
type LifecycleBackend interface {
	VmBackend
	// Start succeeds without changing an already running instance.
	Start(ctx context.Context, name string) error
	// Stop uses the backend's normal stop behavior and succeeds if already stopped.
	Stop(ctx context.Context, name string) error
}

func Start(ctx context.Context, b LifecycleBackend, name string) error {
	return progress.Run(ctx, "Starting "+name+"@"+b.Name(), func() error { return b.Start(ctx, name) })
}

func Stop(ctx context.Context, b LifecycleBackend, name string) error {
	return progress.Run(ctx, "Stopping "+name+"@"+b.Name(), func() error { return b.Stop(ctx, name) })
}

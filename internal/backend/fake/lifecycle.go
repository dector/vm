package fake

import (
	"context"

	"vm/internal/backend"
)

var _ backend.LifecycleBackend = Backend{}

func (b Backend) Start(ctx context.Context, name string) error {
	return b.changeState(ctx, name, backend.StateRunning)
}

func (b Backend) Stop(ctx context.Context, name string) error {
	return b.changeState(ctx, name, backend.StateStopped)
}

func (b Backend) changeState(ctx context.Context, name string, desired backend.State) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for i := range b.Instances {
		if b.Instances[i].Name == name {
			b.Instances[i].State = desired
			return nil
		}
	}
	return backend.ErrInstanceNotFound
}

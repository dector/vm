package fake

import (
	"context"

	"vm/internal/backend"
)

type Backend struct {
	BackendName string
	Instances   []backend.Instance
}

func (b Backend) Name() string {
	return b.BackendName
}

func (Backend) Available() bool {
	return true
}

func (b Backend) List(context.Context) ([]backend.Instance, error) {
	return b.Instances, nil
}

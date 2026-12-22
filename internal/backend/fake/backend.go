package fake

import (
	"context"
	"encoding/json"

	"vm/internal/backend"
)

type Backend struct {
	BackendName string
	Instances   []backend.InstanceDetails
}

func (b Backend) Name() string {
	return b.BackendName
}

func (Backend) Available() bool {
	return true
}

func (b Backend) List(context.Context) ([]backend.Instance, error) {
	instances := make([]backend.Instance, 0, len(b.Instances))
	for _, details := range b.Instances {
		instances = append(instances, details.Instance)
	}
	return instances, nil
}

func (b Backend) Info(_ context.Context, name string) (backend.InstanceDetails, error) {
	for _, details := range b.Instances {
		if details.Name == name {
			raw, err := json.MarshalIndent(details, "", "  ")
			if err != nil {
				return backend.InstanceDetails{}, err
			}
			details.RawJSON = append(raw, '\n')
			return details, nil
		}
	}
	return backend.InstanceDetails{}, backend.ErrInstanceNotFound
}

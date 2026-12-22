package fake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"vm/internal/backend"
)

type Backend struct {
	BackendName string
	Instances   []backend.InstanceDetails
	Shells      map[string][]string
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

// Exec simulates shell probes and sessions without starting a host process.
func (b Backend) Exec(ctx context.Context, name string, terminal *backend.Terminal, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(args) == 0 {
		return errors.New("missing command")
	}
	if !slices.Contains(b.Shells[name], args[0]) {
		return fmt.Errorf("command %q not found", args[0])
	}
	if terminal == nil {
		return nil
	}
	_, err := fmt.Fprintf(terminal.Stdout, "Fake mode: would open %s in %s@%s\n", args[0], name, b.Name())
	return err
}

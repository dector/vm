package smolvm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"vm/internal/backend"
)

func (Backend) Info(ctx context.Context, name string) (backend.InstanceDetails, error) {
	out, err := exec.CommandContext(ctx, "smolvm", "machine", "status", "--name="+name, "--json", "--error-format=json").Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			var failure struct {
				Error struct {
					Code    string
					Message string
				} `json:"error"`
			}
			if json.Unmarshal(exit.Stderr, &failure) == nil {
				if failure.Error.Code == "NOT_FOUND" {
					return backend.InstanceDetails{}, backend.ErrInstanceNotFound
				}
				if failure.Error.Message != "" {
					return backend.InstanceDetails{}, fmt.Errorf("machine status: %s", failure.Error.Message)
				}
			}
		}
		return backend.InstanceDetails{}, fmt.Errorf("machine status: %w", err)
	}

	var machine struct {
		Name      string
		State     string
		CPUs      int
		MemoryMiB uint64                `json:"memory_mib"`
		StorageGB uint64                `json:"storage_gb"`
		OverlayGB uint64                `json:"overlay_gb"`
		Image     string                `json:"image"`
		CreatedAt int64                 `json:"created_at"`
		Ports     []backend.PortMapping `json:"port_mappings"`
		GPU       *bool                 `json:"gpu"`
	}
	if err := json.Unmarshal(out, &machine); err != nil {
		return backend.InstanceDetails{}, fmt.Errorf("decode machine status: %w", err)
	}
	if machine.Name != name {
		return backend.InstanceDetails{}, fmt.Errorf("unexpected machine name %q in status response", machine.Name)
	}
	details := backend.InstanceDetails{
		Instance: backend.Instance{
			Name: machine.Name, Kind: backend.KindVM, State: backend.State(strings.ToLower(machine.State)),
		},
		CPUCount: machine.CPUs, MemoryBytes: machine.MemoryMiB << 20,
		Image: machine.Image, Ports: machine.Ports, GPUEnabled: machine.GPU,
	}
	if machine.CreatedAt > 0 {
		details.CreatedAt = time.Unix(machine.CreatedAt, 0)
	}
	// Despite the JSON field names, smolvm configures both disks in GiB.
	if machine.StorageGB > 0 {
		details.Disks = append(details.Disks, backend.DiskCapacity{Name: "data", Bytes: machine.StorageGB << 30})
	}
	if machine.OverlayGB > 0 {
		details.Disks = append(details.Disks, backend.DiskCapacity{Name: "overlay", Bytes: machine.OverlayGB << 30})
	}
	details.RawJSON = out
	return details, nil
}

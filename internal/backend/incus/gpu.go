package incus

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"

	"vm/internal/backend"
)

var _ backend.GPUBackend = Backend{}

func (b Backend) CheckGPU(ctx context.Context) error {
	out, err := backend.RunOutputCommand(exec.CommandContext(ctx, b.Name(), "query", "--raw", "/1.0"))
	if err != nil {
		return fmt.Errorf("query Incus server: %w", err)
	}
	var response struct {
		Error    string
		Metadata struct {
			Extensions []string `json:"api_extensions"`
		}
	}
	if err := json.Unmarshal(out, &response); err != nil {
		return fmt.Errorf("decode Incus server response: %w", err)
	}
	if response.Error != "" {
		return fmt.Errorf("query Incus server: %s", response.Error)
	}
	if !slices.Contains(response.Metadata.Extensions, "gpu_native_context") {
		return fmt.Errorf("Incus server does not support native-context GPU sharing (requires Incus 7.3 or newer)")
	}
	// The server checks QEMU and the render node on the VM's host at startup.
	return nil
}

func (b Backend) EnableGPU(ctx context.Context, name string) error {
	const device = "vm-shared-gpu"
	snapshot, err := b.Info(ctx, name)
	if err != nil {
		return err
	}
	if snapshot.Kind != backend.KindVM || snapshot.State != backend.StateStopped {
		return fmt.Errorf("native-context GPU configuration requires a stopped Incus VM")
	}
	if snapshot.GPUEnabled != nil && *snapshot.GPUEnabled {
		return nil
	}
	var response struct {
		Metadata struct {
			Devices map[string]map[string]string `json:"expanded_devices"`
		}
	}
	if err := json.Unmarshal(snapshot.RawJSON, &response); err != nil {
		return err
	}
	if _, exists := response.Metadata.Devices[device]; exists {
		return fmt.Errorf("Incus device %q is already in use", device)
	}
	cmd := exec.CommandContext(ctx, b.Name(), "config", "device", "add", "--", name, device, "gpu", "gputype=native-context")
	return backend.RunMutationCommand(ctx, cmd)
}

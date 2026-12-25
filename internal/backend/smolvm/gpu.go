package smolvm

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"vm/internal/backend"
)

var _ backend.GPUBackend = Backend{}

func (b Backend) CheckGPU(ctx context.Context) error {
	out, err := backend.RunOutputCommand(exec.CommandContext(ctx, b.Name(), "machine", "update", "--help"))
	if err != nil {
		return fmt.Errorf("check smolvm GPU support: %w", err)
	}
	if !slices.Contains(strings.Fields(string(out)), "--gpu") {
		return fmt.Errorf("installed smolvm does not support machine update --gpu")
	}

	switch runtime.GOOS {
	case "darwin":
		return nil // The smolvm runtime determines GPU availability on macOS.
	case "linux":
		paths, err := filepath.Glob("/dev/dri/renderD*")
		if err != nil {
			return err
		}
		for _, path := range paths {
			info, err := os.Stat(path)
			if err != nil || info.Mode()&os.ModeCharDevice == 0 {
				continue
			}
			device, err := os.OpenFile(path, os.O_RDWR, 0)
			if err == nil {
				return device.Close()
			}
		}
		return fmt.Errorf("smolvm GPU access needs a read/write accessible /dev/dri/renderD* device")
	default:
		return fmt.Errorf("smolvm GPU access is not supported on %s", runtime.GOOS)
	}
}

func (b Backend) EnableGPU(ctx context.Context, name string) error {
	return backend.RunMutationCommand(ctx, exec.CommandContext(ctx, b.Name(), "machine", "update", "--name="+name, "--gpu"))
}

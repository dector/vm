package ability

import (
	"context"
	"fmt"
	"io"
	"strings"

	"vm/internal/backend"
	"vm/internal/progress"
)

func CheckGPU(ctx context.Context, b backend.GPUBackend) error {
	return progress.Run(ctx, "Checking GPU support", func() error { return b.CheckGPU(ctx) })
}

// ConfigureGPU applies shared GPU settings before boot and confirms they persisted.
func ConfigureGPU(ctx context.Context, b backend.GPUBackend, name string) error {
	return progress.Run(ctx, "Configuring shared GPU", func() error { return configureGPU(ctx, b, name) })
}

func configureGPU(ctx context.Context, b backend.GPUBackend, name string) error {
	before, err := b.Info(ctx, name)
	if err != nil {
		return fmt.Errorf("inspect GPU configuration: %w", err)
	}
	if before.Kind != backend.KindVM || (before.State != backend.StateStopped && before.State != backend.StateCreated) {
		return fmt.Errorf("GPU configuration requires a stopped VM, but %q is %s (%s)", name, before.State, before.Kind)
	}
	if before.GPUEnabled == nil {
		return fmt.Errorf("backend %q did not report shared GPU configuration", b.Name())
	}
	if *before.GPUEnabled {
		return nil
	}
	if err := b.EnableGPU(ctx, name); err != nil {
		return fmt.Errorf("could not enable shared GPU (configuration not confirmed): %w", err)
	}
	after, err := b.Info(ctx, name)
	if err != nil {
		return fmt.Errorf("could not confirm whether GPU configuration was applied: %w", err)
	}
	if after.GPUEnabled == nil || !*after.GPUEnabled {
		return fmt.Errorf("backend %q did not confirm shared GPU was enabled", b.Name())
	}
	return nil
}

func provisionGPU(ctx context.Context, b backend.GPUBackend, name string, stdout, stderr io.Writer) error {
	system, err := DetectGuestSystem(ctx, b, name)
	if err != nil {
		return err
	}
	virtio := b.Name() == "smolvm"
	packages := []string{"vulkan-tools"}
	hint := "the guest needs a Mesa driver matching the host GPU's DRM native context"
	if virtio {
		packages = append(packages, "vulkan-virtio")
		hint = "the guest needs a Mesa build with Venus/virtio Vulkan support"
	} else if system.ID != "alpine" {
		packages = append(packages, "vulkan-native")
	} else {
		// Alpine splits native Vulkan drivers by vendor; there is no generic package.
		hint = "install the Alpine Mesa Vulkan driver matching the host GPU (for example mesa-vulkan-ati or mesa-vulkan-intel)"
	}
	if err := installPackages(ctx, b, name, system, packages, stdout, stderr); err != nil {
		return fmt.Errorf("install guest Vulkan packages: %w", err)
	}
	device, err := progress.Value(ctx, "Verifying GPU acceleration", func() (string, error) {
		out, err := b.CommandOutput(ctx, name, "vulkaninfo", "--summary")
		if err != nil {
			return "", fmt.Errorf("run vulkaninfo: %w; %s", err, hint)
		}
		device := acceleratedDevice(string(out), virtio)
		if device == "" {
			return "", fmt.Errorf("no accelerated Vulkan device detected (software rendering does not count); %s", hint)
		}
		return device, nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "GPU verified: "+device)
	return err
}

func acceleratedDevice(summary string, virtio bool) string {
	fields := map[string]string{}
	device := func() string {
		name := fields["deviceName"]
		identity := strings.ToLower(name + " " + fields["driverName"] + " " + fields["driverID"] + " " + fields["driverInfo"])
		if name == "" || fields["deviceType"] == "" || strings.Contains(fields["deviceType"], "CPU") {
			return ""
		}
		for _, software := range []string{"llvmpipe", "lavapipe", "swiftshader", "softpipe", "software rasterizer"} {
			if strings.Contains(identity, software) {
				return ""
			}
		}
		if virtio && !strings.Contains(identity, "venus") && !strings.Contains(identity, "virtio-gpu") {
			return ""
		}
		return name
	}
	inDevice := false
	for line := range strings.SplitSeq(summary, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "GPU") && strings.HasSuffix(line, ":") {
			if name := device(); name != "" {
				return name
			}
			clear(fields)
			inDevice = true
			continue
		}
		if key, value, ok := strings.Cut(line, "="); ok && inDevice {
			fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return device()
}

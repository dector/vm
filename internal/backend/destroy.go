package backend

import (
	"context"
	"fmt"
)

// DestroyBackend permanently deletes a single stopped VM.
type DestroyBackend interface {
	VmBackend
	Destroy(ctx context.Context, expected InstanceDetails) error
}

func CheckDestroy(instance Instance, backendName string) error {
	target := instance.Name + "@" + backendName
	if instance.Kind != KindVM {
		return fmt.Errorf("cannot destroy %q: only VMs can be destroyed", target)
	}
	switch instance.State {
	case StateStopped:
		return nil
	case StateRunning:
		return fmt.Errorf("cannot destroy %q: VM is running; run vm down %s first", target, target)
	case StateUnknown:
		return fmt.Errorf("cannot destroy %q: VM state is unknown", target)
	default:
		return fmt.Errorf("cannot destroy %q: VM must be stopped (state: %q)", target, instance.State)
	}
}

package backend

import "context"

// CreateDefaults holds a backend's VM defaults. Nil sizes defer to the backend.
type CreateDefaults struct {
	Image     string
	CPUs      *uint
	MemoryMiB *uint64
	DiskGiB   *uint64 // Writable root disk (overlay on SmolVM).
}

// CreationBackend creates a stopped VM, using its default image if image is empty.
type CreationBackend interface {
	VmBackend
	Create(ctx context.Context, name, image string) error
}

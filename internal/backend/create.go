package backend

import "context"

// CreateDefaults holds a backend's VM defaults. Nil sizes defer to the backend.
type CreateDefaults struct {
	Image     string
	CPUs      *uint
	MemoryMiB *uint64
	DiskGiB   *uint64 // Writable root disk (overlay on SmolVM).
}

type CreateOptions struct {
	Image  string // Empty uses the backend default.
	NoBoot bool   // Preserve the SmolVM image's startup command and user.
}

// CreationBackend creates a stopped VM.
type CreationBackend interface {
	VmBackend
	Create(ctx context.Context, name string, opts CreateOptions) error
}

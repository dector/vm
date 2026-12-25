package backend

import "context"

// GPUBackend configures shared GPU acceleration on a stopped VM.
// Info must report GPUEnabled for supported instances.
type GPUBackend interface {
	LifecycleBackend
	RootCommandBackend
	CheckGPU(ctx context.Context) error
	EnableGPU(ctx context.Context, name string) error
}

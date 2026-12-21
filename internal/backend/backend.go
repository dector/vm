package backend

import (
	"context"
	"errors"
)

var (
	ErrListNotImplemented = errors.New("listing is not implemented")
	ErrInfoNotImplemented = errors.New("instance info is not implemented")
	ErrInstanceNotFound   = errors.New("instance not found")
)

type Kind string

const (
	KindVM        Kind = "VM"
	KindContainer Kind = "container"
)

type State string

const (
	StateUnknown  State = ""
	StateRunning  State = "running"
	StateStopped  State = "stopped"
	StateStarting State = "starting"
	StateStopping State = "stopping"
	StateError    State = "error"
	StateFailed   State = "failed"
	StateCrashed  State = "crashed"
)

type Instance struct {
	Name  string
	Kind  Kind
	State State
}

// InstanceDetails is the backend's response for a single machine.
type InstanceDetails struct {
	Instance
}

type VmBackend interface {
	Name() string
	Available() bool
	List(context.Context) ([]Instance, error)
	// Info returns ErrInstanceNotFound if the named machine does not exist.
	Info(ctx context.Context, name string) (InstanceDetails, error)
}

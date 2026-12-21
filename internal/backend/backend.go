package backend

import (
	"context"
	"errors"
)

var ErrListNotImplemented = errors.New("listing is not implemented")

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

type VmBackend interface {
	Name() string
	Available() bool
	List(context.Context) ([]Instance, error)
}

package backend

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrListNotImplemented = errors.New("listing is not implemented")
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
	StateCreated  State = "created"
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
	CPUCount      int
	CPUPinning    string
	CPUAllowance  string
	MemoryBytes   uint64
	MemoryPercent string
	Disks         []DiskCapacity
	Image         string
	CreatedAt     time.Time
	IPAddresses   []string
	Ports         []PortMapping
	// GPUEnabled reports shared GPU configuration, not acceleration in the guest.
	GPUEnabled *bool `json:"-"`
	// RawJSON is the original backend response, or a synthetic one in fake mode.
	RawJSON json.RawMessage `json:"-"`
}

type DiskCapacity struct {
	Name  string
	Bytes uint64
}

type PortMapping struct {
	Host     uint16
	Guest    uint16
	Protocol string
}

type VmBackend interface {
	Name() string
	Available() bool
	List(context.Context) ([]Instance, error)
	// Info returns ErrInstanceNotFound if the named machine does not exist.
	Info(ctx context.Context, name string) (InstanceDetails, error)
}

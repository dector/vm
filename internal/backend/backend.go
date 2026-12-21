package backend

type VmBackend interface {
	Name() string
	Available() bool
}

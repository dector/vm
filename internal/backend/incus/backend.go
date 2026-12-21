package incus

import "os/exec"

type Backend struct{}

func (Backend) Name() string {
	return "incus"
}

func (b Backend) Available() bool {
	_, err := exec.LookPath(b.Name())
	return err == nil
}

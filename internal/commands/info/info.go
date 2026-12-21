package info

import "os/exec"

type Incus struct {
	IsInstalled bool
}

type SmolVM struct {
	IsInstalled bool
}

type Result struct {
	Incus  Incus
	SmolVM SmolVM
}

func Check() Result {
	_, incusErr := exec.LookPath("incus")
	_, smolVMErr := exec.LookPath("smolvm")
	return Result{
		Incus:  Incus{IsInstalled: incusErr == nil},
		SmolVM: SmolVM{IsInstalled: smolVMErr == nil},
	}
}

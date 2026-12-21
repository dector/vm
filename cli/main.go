package main

import (
	"context"
	"fmt"
	"os"

	"vm/internal/app"
	"vm/internal/backend"
	"vm/internal/backend/fake"
	"vm/internal/backend/incus"
	"vm/internal/backend/smolvm"
)

func main() {
	cmd := app.New(app.Dependencies{Backends: selectBackends(os.Getenv("VM_FAKE_BE"))})
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func selectBackends(fakeMode string) []backend.VmBackend {
	if fakeMode == "1" {
		return []backend.VmBackend{
			fake.Backend{
				BackendName: "incus",
				Instances: []backend.Instance{
					{Name: "dev-box", Kind: backend.KindVM, State: backend.StateRunning},
					{Name: "web", Kind: backend.KindContainer, State: backend.StateRunning},
				},
			},
			fake.Backend{
				BackendName: "smolvm",
				Instances: []backend.Instance{
					{Name: "sandbox", Kind: backend.KindVM, State: backend.StateStopped},
				},
			},
		}
	}
	return []backend.VmBackend{incus.Backend{}, smolvm.Backend{}}
}

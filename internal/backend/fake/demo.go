package fake

import (
	"time"

	"vm/internal/backend"
)

// DemoBackends supplies a varied, deterministic fleet for VM_FAKE_BE=1.
func DemoBackends() []backend.VmBackend {
	const (
		mib = 1 << 20
		gib = 1 << 30
	)
	return []backend.VmBackend{
		Backend{
			BackendName: "incus",
			Shells: map[string][]string{
				"dev-box": {"bash", "sh"},
				"web":     {"bash", "sh"},
			},
			Instances: []backend.InstanceDetails{
				{
					Instance:    backend.Instance{Name: "dev-box", Kind: backend.KindVM, State: backend.StateRunning},
					CPUCount:    4,
					MemoryBytes: 8 * gib,
					Disks:       []backend.DiskCapacity{{Name: "root", Bytes: 40 * gib}},
					Image:       "Debian 12",
					CreatedAt:   time.Date(2026, 2, 2, 10, 15, 0, 0, time.UTC),
					IPAddresses: []string{"192.0.2.10", "2001:db8::10"},
				},
				{
					Instance:    backend.Instance{Name: "web", Kind: backend.KindContainer, State: backend.StateRunning},
					CPUCount:    1,
					MemoryBytes: 768 * mib,
					Disks:       []backend.DiskCapacity{{Name: "root", Bytes: 5 * gib}},
					Image:       "Ubuntu 24.04 LTS",
					CreatedAt:   time.Date(2026, 2, 6, 15, 45, 0, 0, time.UTC),
					IPAddresses: []string{"192.0.2.20"},
				},
				{
					Instance:    backend.Instance{Name: "dev", Kind: backend.KindVM, State: backend.StateStopped},
					CPUPinning:  "2-3",
					MemoryBytes: 4 * gib,
					Disks:       []backend.DiskCapacity{{Name: "root", Bytes: 25 * gib}},
					Image:       "Fedora 43",
					CreatedAt:   time.Date(2026, 2, 9, 8, 30, 0, 0, time.UTC),
				},
			},
		},
		Backend{
			BackendName: "smolvm",
			Shells: map[string][]string{
				"dev": {"sh"},
			},
			Instances: []backend.InstanceDetails{
				{
					Instance:    backend.Instance{Name: "sandbox", Kind: backend.KindVM, State: backend.StateStopped},
					CPUCount:    1,
					MemoryBytes: 512 * mib,
					Disks:       []backend.DiskCapacity{{Name: "data", Bytes: 4 * gib}},
					Image:       "alpine:3.23",
					CreatedAt:   time.Date(2026, 2, 11, 12, 0, 0, 0, time.UTC),
				},
				{
					Instance:    backend.Instance{Name: "dev", Kind: backend.KindVM, State: backend.StateRunning},
					CPUCount:    2,
					MemoryBytes: 1536 * mib,
					Disks: []backend.DiskCapacity{
						{Name: "data", Bytes: 12 * gib},
						{Name: "overlay", Bytes: 2 * gib},
					},
					Image:     "node:24-alpine",
					CreatedAt: time.Date(2026, 2, 12, 9, 5, 0, 0, time.UTC),
					Ports: []backend.PortMapping{
						{Host: 8080, Guest: 3000, Protocol: "tcp"},
						{Host: 5353, Guest: 53, Protocol: "udp"},
					},
				},
			},
		},
	}
}

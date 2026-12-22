package info

import (
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"vm/internal/backend"
	"vm/internal/info"
)

func render(w io.Writer, details info.Details) error {
	state := string(details.State)
	if details.State == backend.StateUnknown {
		state = "Unknown"
	} else {
		first, size := utf8.DecodeRuneInString(state)
		state = string(unicode.ToUpper(first)) + state[size:]
	}

	const missing = "—"
	var cpu []string
	if details.CPUCount > 0 {
		unit := "vCPU"
		if details.Kind == backend.KindContainer {
			unit = "CPU"
		}
		if details.CPUCount > 1 {
			unit += "s"
		}
		value := fmt.Sprintf("%d %s", details.CPUCount, unit)
		if details.Kind == backend.KindContainer {
			value += " limit"
		}
		cpu = append(cpu, value)
	}
	if details.CPUPinning != "" {
		cpu = append(cpu, "pinned to cores "+details.CPUPinning)
	}
	if details.CPUAllowance != "" {
		cpu = append(cpu, "allowance "+details.CPUAllowance)
	}
	if len(cpu) == 0 {
		cpu = append(cpu, missing)
	}

	memory := missing
	if details.MemoryBytes > 0 {
		memory = formatBytes(details.MemoryBytes)
	} else if details.MemoryPercent != "" {
		memory = details.MemoryPercent + " of host RAM"
	}
	if memory != missing && details.Kind == backend.KindContainer {
		memory += " limit"
	}

	var disks []string
	for _, disk := range details.Disks {
		value := formatBytes(disk.Bytes) + " capacity"
		if disk.Name != "" {
			value += " (" + disk.Name + ")"
		}
		disks = append(disks, value)
	}
	if len(disks) == 0 {
		disks = append(disks, missing)
	}

	var out strings.Builder
	fmt.Fprintf(&out, "%s · %s · %s · %s\n\n", details.Name, details.Backend.Name(), details.Kind, state)
	row := func(label, value string) { fmt.Fprintf(&out, "%-9s%s\n", label, value) }
	row("CPU", strings.Join(cpu, ", "))
	row("Memory", memory)
	row("Storage", strings.Join(disks, ", "))
	if details.Image != "" {
		row("Image", details.Image)
	}
	if !details.CreatedAt.IsZero() {
		row("Created", details.CreatedAt.UTC().Format("2006-01-02 15:04 UTC"))
	}
	if len(details.IPAddresses) > 0 {
		row("IPs", strings.Join(details.IPAddresses, ", "))
	}
	if len(details.Ports) > 0 {
		ports := make([]string, 0, len(details.Ports))
		for _, port := range details.Ports {
			mapping := fmt.Sprintf("%d → %d", port.Host, port.Guest)
			if port.Protocol != "" {
				mapping += "/" + port.Protocol
			}
			ports = append(ports, mapping)
		}
		row("Ports", strings.Join(ports, ", "))
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func formatBytes(bytes uint64) string {
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	value, unit := float64(bytes), 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".") + " " + units[unit]
}

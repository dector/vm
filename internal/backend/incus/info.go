package incus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"vm/internal/backend"
)

func (Backend) Info(ctx context.Context, name string) (backend.InstanceDetails, error) {
	if name == "." || name == ".." || strings.ContainsAny(name, "/:") {
		return backend.InstanceDetails{}, backend.ErrInstanceNotFound
	}
	path := "/1.0/instances/" + url.PathEscape(name) + "?recursion=1"
	out, err := exec.CommandContext(ctx, "incus", "query", "--raw", path).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return backend.InstanceDetails{}, fmt.Errorf("query instance: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return backend.InstanceDetails{}, fmt.Errorf("query instance: %w", err)
	}

	var response struct {
		Type      string
		Error     string
		ErrorCode int `json:"error_code"`
		Metadata  struct {
			Name            string
			Type            string
			Status          string
			CreatedAt       time.Time                    `json:"created_at"`
			ExpandedConfig  map[string]string            `json:"expanded_config"`
			ExpandedDevices map[string]map[string]string `json:"expanded_devices"`
			State           struct {
				Network map[string]struct {
					Addresses []struct{ Address, Scope string }
				}
			}
		}
	}
	if err := json.Unmarshal(out, &response); err != nil {
		return backend.InstanceDetails{}, fmt.Errorf("decode instance response: %w", err)
	}
	if response.Type == "error" {
		if response.ErrorCode == http.StatusNotFound {
			return backend.InstanceDetails{}, backend.ErrInstanceNotFound
		}
		return backend.InstanceDetails{}, fmt.Errorf("query instance: %s (status %d)", response.Error, response.ErrorCode)
	}
	machine := response.Metadata
	if machine.Name != name {
		return backend.InstanceDetails{}, fmt.Errorf("unexpected instance name %q in query response", machine.Name)
	}
	kind := backend.Kind(machine.Type)
	if machine.Type == "virtual-machine" {
		kind = backend.KindVM
	}
	config := machine.ExpandedConfig
	details := backend.InstanceDetails{
		Instance:  backend.Instance{Name: machine.Name, Kind: kind, State: backend.State(strings.ToLower(machine.Status))},
		CreatedAt: machine.CreatedAt, CPUAllowance: config["limits.cpu.allowance"],
		Image: strings.TrimSpace(config["image.os"] + " " + config["image.release"]),
	}
	if details.Image == "" {
		details.Image = config["image.description"]
	}
	if cpu := config["limits.cpu"]; cpu != "" {
		if count, err := strconv.Atoi(cpu); err == nil {
			details.CPUCount = count
		} else {
			details.CPUPinning = cpu
		}
	}
	if memory := config["limits.memory"]; strings.HasSuffix(memory, "%") {
		details.MemoryPercent = memory
	} else {
		details.MemoryBytes = parseByteSize(memory)
	}
	if kind == backend.KindVM {
		enabled := false
		for _, device := range machine.ExpandedDevices {
			if device["type"] == "gpu" && device["gputype"] == "native-context" {
				enabled = true
				break
			}
		}
		details.GPUEnabled = &enabled
	}
	for _, device := range machine.ExpandedDevices {
		if device["type"] == "disk" && device["path"] == "/" {
			if size := parseByteSize(device["size"]); size > 0 {
				details.Disks = append(details.Disks, backend.DiskCapacity{Name: "root", Bytes: size})
			}
			break
		}
	}
	for _, iface := range machine.State.Network {
		for _, address := range iface.Addresses {
			if address.Scope == "global" && address.Address != "" {
				details.IPAddresses = append(details.IPAddresses, address.Address)
			}
		}
	}
	slices.Sort(details.IPAddresses)
	details.IPAddresses = slices.Compact(details.IPAddresses)
	details.RawJSON = out
	return details, nil
}

func parseByteSize(value string) uint64 {
	end := strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(value)
	}
	count, err := strconv.ParseUint(value[:end], 10, 64)
	if err != nil {
		return 0
	}
	unit := strings.TrimSpace(value[end:])
	if unit == "" || unit == "B" || unit == "bytes" {
		return count
	}
	base := uint64(0)
	switch {
	case len(unit) == 2 && strings.HasSuffix(unit, "B"):
		base = 1000
	case len(unit) == 3 && strings.HasSuffix(unit, "iB"):
		base = 1024
	default:
		return 0
	}
	power := strings.IndexByte("KMGTPE", strings.ToUpper(unit[:1])[0]) + 1
	if power == 0 {
		return 0
	}
	for range power {
		if count > math.MaxUint64/base {
			return 0
		}
		count *= base
	}
	return count
}

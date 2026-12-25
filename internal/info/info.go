package info

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"vm/internal/backend"
	"vm/internal/progress"
)

// Details describes a machine and the backend that provides it.
type Details struct {
	backend.InstanceDetails
	Backend backend.VmBackend
}

// Lookup resolves a machine by name or by name@backend.
func Lookup(ctx context.Context, backends []backend.VmBackend, target string) (Details, error) {
	name, qualifier, qualified := strings.Cut(target, "@")
	if name == "" || (qualified && (qualifier == "" || strings.Contains(qualifier, "@"))) {
		return Details{}, fmt.Errorf("invalid instance name %q: expected <name>[@backend]", target)
	}

	var matches []Details
	var errs []error
	knownBackend := false
	for _, b := range backends {
		backendName := b.Name()
		if qualified && backendName != qualifier {
			continue
		}
		knownBackend = true
		if !b.Available() {
			if qualified {
				return Details{}, fmt.Errorf("backend %q is unavailable", qualifier)
			}
			continue
		}
		done := progress.Slow(ctx, "Looking up "+name+" on "+backendName)
		details, err := b.Info(ctx, name)
		done()
		if errors.Is(err, backend.ErrInstanceNotFound) {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", backendName, err))
			continue
		}
		matches = append(matches, Details{InstanceDetails: details, Backend: b})
	}

	if qualified && !knownBackend {
		return Details{}, fmt.Errorf("unknown backend %q", qualifier)
	}
	if len(matches) > 1 {
		var choices []string
		for _, m := range matches {
			choices = append(choices, m.Name+"@"+m.Backend.Name())
		}
		slices.Sort(choices)
		return Details{}, fmt.Errorf("instance %q is ambiguous: try %s", target, strings.Join(choices, " or "))
	}
	if err := errors.Join(errs...); err != nil {
		return Details{}, err
	}
	if len(matches) == 0 {
		return Details{}, fmt.Errorf("instance %q not found", target)
	}
	return matches[0], nil
}

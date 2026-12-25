package ls

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/progress"
)

type entry struct {
	backend.Instance
	backendName string
}

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:  "ls",
		Usage: "List VMs and containers",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return list(ctx, cmd.Writer, backends)
		},
	}
}

func list(ctx context.Context, w io.Writer, backends []backend.VmBackend) error {
	groups := make(map[backend.State][]entry)
	var errs []error
	for _, b := range backends {
		if !b.Available() {
			continue
		}
		name := b.Name()
		done := progress.Slow(ctx, "Querying "+name)
		instances, err := b.List(ctx)
		done()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		for _, instance := range instances {
			state := backend.State(strings.ToLower(string(instance.State)))
			groups[state] = append(groups[state], entry{Instance: instance, backendName: name})
		}
	}

	if len(groups) > 0 {
		errs = append(errs, printGroups(w, groups))
	} else if len(errs) == 0 {
		_, err := fmt.Fprintln(w, "No VMs or containers found.")
		return err
	}
	return errors.Join(errs...)
}

func printGroups(w io.Writer, groups map[backend.State][]entry) error {
	states := slices.Collect(maps.Keys(groups))
	slices.SortFunc(states, func(a, b backend.State) int {
		return cmp.Or(cmp.Compare(stateOrder(a), stateOrder(b)), cmp.Compare(a, b))
	})

	var out strings.Builder
	for _, state := range states {
		group := groups[state]
		slices.SortFunc(group, func(a, b entry) int {
			return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.backendName, b.backendName))
		})
		fmt.Fprintf(&out, "\n%s · %d\n", stateLabel(state), len(group))
		for i, inst := range group {
			branch, continuation := "├─", "│ "
			if i == len(group)-1 {
				branch, continuation = "└─", "  "
			}
			fmt.Fprintf(&out, "%s %s %s\n%s   %s · %s\n",
				branch, stateIcon(state), inst.Name, continuation, inst.backendName, inst.Kind)
		}
	}
	out.WriteByte('\n')
	_, err := io.WriteString(w, out.String())
	return err
}

func stateOrder(state backend.State) int {
	switch state {
	case backend.StateRunning:
		return 0
	case backend.StateStopped:
		return 1
	default:
		return 2
	}
}

func stateLabel(state backend.State) string {
	if state == backend.StateUnknown {
		return "Unknown"
	}
	first, size := utf8.DecodeRuneInString(string(state))
	return string(unicode.ToUpper(first)) + string(state[size:])
}

func stateIcon(state backend.State) string {
	switch state {
	case backend.StateRunning:
		return "●"
	case backend.StateStopped:
		return "○"
	case backend.StateStarting, backend.StateStopping:
		return "◐"
	case backend.StateError, backend.StateFailed, backend.StateCrashed:
		return "!"
	default:
		return "?"
	}
}

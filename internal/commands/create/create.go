package create

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
)

const argsUsage = "<name> --on <backend> [--image <image>] [--up]"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "new",
		Usage:     "Create a VM on the selected backend",
		ArgsUsage: argsUsage,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "on", Usage: "Backend to create the VM on", Required: true},
			&cli.StringFlag{Name: "image", Usage: "Backend-native image reference (default: Fedora 45)"},
			&cli.BoolFlag{Name: "up", Usage: "Start the VM after creating it"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("usage: vm new %s", argsUsage)
	}
	name := cmd.Args().First()
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "-") ||
		strings.ContainsAny(name, "@/:") || strings.ContainsFunc(name, unicode.IsSpace) {
		return fmt.Errorf("invalid VM name %q: expected a plain name; select the backend with --on", name)
	}
	on := cmd.String("on")
	if strings.TrimSpace(on) == "" {
		return errors.New("--on requires a non-empty backend name")
	}
	image := cmd.String("image")
	if cmd.IsSet("image") && strings.TrimSpace(image) == "" {
		return errors.New("--image requires a non-empty image reference")
	}

	for _, b := range backends {
		if b.Name() != on {
			continue
		}
		if !b.Available() {
			return fmt.Errorf("backend %q is unavailable", on)
		}
		creator, ok := b.(backend.CreationBackend)
		if !ok {
			return fmt.Errorf("backend %q does not support vm new", on)
		}
		var starter backend.LifecycleBackend
		if cmd.Bool("up") {
			starter, ok = b.(backend.LifecycleBackend)
			if !ok {
				return fmt.Errorf("backend %q does not support vm new --up", on)
			}
		}

		if err := creator.Create(ctx, name, image); err != nil {
			return err
		}
		target := name + "@" + on
		if starter != nil {
			if err := starter.Start(ctx, name); err != nil {
				return fmt.Errorf("created %s but could not start it: %w", target, err)
			}
			_, err := fmt.Fprintf(cmd.Writer, "Created and started %s\n", target)
			return err
		}
		_, err := fmt.Fprintf(cmd.Writer, "Created %s (stopped)\n", target)
		return err
	}
	return fmt.Errorf("unknown backend %q", on)
}

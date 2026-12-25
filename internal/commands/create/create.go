package create

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/blueprint"
)

const argsUsage = "<name> (--on <backend> | --from <path-or-url> [--name <blueprint>]) [--image <image>] [--up]"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "new",
		Usage:     "Create a VM on the selected backend",
		ArgsUsage: argsUsage,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "on", Usage: "Backend to create the VM on (conflicts with --from)"},
			&cli.StringFlag{Name: "from", Usage: "Load a blueprint registry from a local file or HTTPS URL"},
			&cli.StringFlag{Name: "name", Usage: "Select a named blueprint from the registry"},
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
		return fmt.Errorf("invalid VM name %q: expected a plain name", name)
	}
	on, image, err := resolve(ctx, cmd)
	if err != nil {
		return err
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

func resolve(ctx context.Context, cmd *cli.Command) (kind, image string, err error) {
	onSet, fromSet, nameSet := cmd.IsSet("on"), cmd.IsSet("from"), cmd.IsSet("name")
	switch {
	case onSet && fromSet:
		return "", "", errors.New("--on and --from are mutually exclusive")
	case nameSet && !fromSet:
		return "", "", errors.New("--name requires --from")
	case !onSet && !fromSet:
		return "", "", errors.New("specify --on or --from")
	}

	image = cmd.String("image")
	if cmd.IsSet("image") && strings.TrimSpace(image) == "" {
		return "", "", errors.New("--image requires a non-empty image reference")
	}
	if onSet {
		kind = cmd.String("on")
		if strings.TrimSpace(kind) == "" {
			return "", "", errors.New("--on requires a non-empty backend name")
		}
		return kind, image, nil
	}

	source, selection := cmd.String("from"), cmd.String("name")
	if strings.TrimSpace(source) == "" {
		return "", "", errors.New("--from requires a non-empty registry path or URL")
	}
	if nameSet && strings.TrimSpace(selection) == "" {
		return "", "", errors.New("--name requires a non-empty blueprint name")
	}
	registry, err := blueprint.Load(ctx, source)
	if err != nil {
		return "", "", err
	}
	bp, err := registry.Select(selection)
	if err != nil {
		return "", "", err
	}
	if image == "" {
		image = bp.Image
	}
	return bp.Kind, image, nil
}

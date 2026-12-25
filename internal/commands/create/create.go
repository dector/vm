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
	"vm/internal/progress"
)

const argsUsage = "<name> (--on <backend> | --from <path-or-url> [--name <blueprint>]) [--image <image>] [--use <ability>] [--unuse <ability>] [--install-optional] [--no-boot] [--up]"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:                      "new",
		Usage:                     "Create a VM on the selected backend",
		ArgsUsage:                 argsUsage,
		DisableSliceFlagSeparator: true,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "on", Usage: "Backend to create the VM on (conflicts with --from)"},
			&cli.StringFlag{Name: "from", Usage: "Load a blueprint registry from a local file or HTTPS URL"},
			&cli.StringFlag{Name: "name", Usage: "Select a named blueprint from the registry"},
			&cli.StringFlag{Name: "image", Usage: "Backend-native image reference (default: Fedora 45)"},
			&cli.StringSliceFlag{Name: "use", Usage: "Enable an ability (repeatable)"},
			&cli.StringSliceFlag{Name: "unuse", Usage: "Skip an ability, including the default seed (repeatable)"},
			&cli.BoolFlag{Name: "install-optional", Usage: "Install optional ability dependencies"},
			&cli.BoolFlag{Name: "no-boot", Usage: "SmolVM: keep the image command and user instead of running /etc/vm/boot.d hooks as root"},
			&cli.BoolFlag{Name: "up", Usage: "Leave the VM running after creation and provisioning"},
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
	bp, err := resolve(ctx, cmd)
	if err != nil {
		return err
	}

	on := bp.Kind
	opts := backend.CreateOptions{Image: bp.Image, NoBoot: cmd.Bool("no-boot")}
	if opts.NoBoot && on != "smolvm" {
		return errors.New("--no-boot is only supported on smolvm")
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
		plan, err := selectAbilities(bp, cmd.StringSlice("use"), cmd.StringSlice("unuse"), cmd.Bool("install-optional"))
		if err != nil {
			return err
		}
		if err := plan.checkBackend(ctx, b); err != nil {
			return err
		}
		keepRunning := cmd.Bool("up")
		var starter backend.LifecycleBackend
		if keepRunning || len(plan.selection.Roots) != 0 {
			starter, ok = b.(backend.LifecycleBackend)
			if !ok {
				return fmt.Errorf("backend %q does not support starting VMs for vm new", on)
			}
		}

		target := name + "@" + on
		if err := progress.Run(ctx, "Creating "+target, func() error {
			return creator.Create(ctx, name, opts)
		}); err != nil {
			return err
		}
		if starter != nil {
			if err := plan.provision(ctx, starter, name, keepRunning, cmd.Writer, cmd.ErrWriter); err != nil {
				return fmt.Errorf("created %s but setup did not complete: %w", target, err)
			}
			if keepRunning {
				_, err := fmt.Fprintf(cmd.Writer, "Created and started %s\n", target)
				return err
			}
		}
		_, err = fmt.Fprintf(cmd.Writer, "Created %s (stopped)\n", target)
		return err
	}
	return fmt.Errorf("unknown backend %q", on)
}

func resolve(ctx context.Context, cmd *cli.Command) (blueprint.Blueprint, error) {
	onSet, fromSet, nameSet := cmd.IsSet("on"), cmd.IsSet("from"), cmd.IsSet("name")
	switch {
	case onSet && fromSet:
		return blueprint.Blueprint{}, errors.New("--on and --from are mutually exclusive")
	case nameSet && !fromSet:
		return blueprint.Blueprint{}, errors.New("--name requires --from")
	case !onSet && !fromSet:
		return blueprint.Blueprint{}, errors.New("specify --on or --from")
	}

	image := cmd.String("image")
	if cmd.IsSet("image") && strings.TrimSpace(image) == "" {
		return blueprint.Blueprint{}, errors.New("--image requires a non-empty image reference")
	}
	if onSet {
		kind := cmd.String("on")
		if strings.TrimSpace(kind) == "" {
			return blueprint.Blueprint{}, errors.New("--on requires a non-empty backend name")
		}
		bp := blueprint.Blueprint{Kind: kind}
		bp.Image = image
		return bp, nil
	}

	source, selection := cmd.String("from"), cmd.String("name")
	if strings.TrimSpace(source) == "" {
		return blueprint.Blueprint{}, errors.New("--from requires a non-empty registry path or URL")
	}
	if nameSet && strings.TrimSpace(selection) == "" {
		return blueprint.Blueprint{}, errors.New("--name requires a non-empty blueprint name")
	}
	registry, err := progress.Value(ctx, "Loading blueprint registry", func() (blueprint.Registry, error) {
		return blueprint.Load(ctx, source)
	})
	if err != nil {
		return blueprint.Blueprint{}, err
	}
	bp, err := registry.Select(selection)
	if err != nil {
		return blueprint.Blueprint{}, err
	}
	if image != "" {
		bp.Image = image
	}
	return bp, nil
}

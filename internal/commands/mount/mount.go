package mount

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"vm/internal/backend"
	"vm/internal/info"
	"vm/internal/progress"
)

const argsUsage = "<name>[@backend] <host-dir>:<vm-dir>"

func New(backends []backend.VmBackend) *cli.Command {
	return &cli.Command{
		Name:      "mount",
		Usage:     "Share a host directory read-write with a running SmolVM VM until it stops",
		ArgsUsage: argsUsage,
		Action:    func(ctx context.Context, cmd *cli.Command) error { return run(ctx, cmd, backends) },
	}
}

func run(ctx context.Context, cmd *cli.Command, backends []backend.VmBackend) error {
	if cmd.Args().Len() != 2 {
		return fmt.Errorf("usage: vm mount %s", argsUsage)
	}
	target := cmd.Args().First()
	hostDir, guestDir, ok := strings.Cut(cmd.Args().Get(1), ":")
	if !ok || hostDir == "" || !path.IsAbs(guestDir) || strings.ContainsAny(guestDir, ":\x00") || strings.ContainsRune(hostDir, '\x00') {
		return fmt.Errorf("expected <host-dir>:<vm-dir> with an absolute VM path and no mount options")
	}

	instance, err := info.Lookup(ctx, backends, target)
	if err != nil {
		return err
	}
	b, ok := instance.Backend.(backend.MountBackend)
	if !ok {
		return fmt.Errorf("backend %q does not support vm mount", instance.Backend.Name())
	}
	if instance.Kind != backend.KindVM {
		return fmt.Errorf("vm mount is supported only on VMs")
	}
	if instance.State != backend.StateRunning {
		return fmt.Errorf("VM %q must be running to mount a directory; start it with `vm up %q`", target, target)
	}

	done := progress.Slow(ctx, "Checking host directory")
	hostDir, err = resolveHostDir(hostDir)
	done()
	if err != nil {
		return err
	}
	if err := progress.Run(ctx, "Mounting directory in "+target, func() error {
		return b.Mount(ctx, instance.Name, hostDir, guestDir)
	}); err != nil {
		return fmt.Errorf("mount directory in %q: %w", target, err)
	}
	_, err = fmt.Fprintf(cmd.Writer, "Mounted %s at %s in %s\n", hostDir, guestDir, target)
	return err
}

func resolveHostDir(dir string) (string, error) {
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve host directory: %w", err)
	}
	if strings.ContainsRune(abs, ':') {
		return "", fmt.Errorf("host directory %q cannot contain a colon", abs)
	}
	stat, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("access host directory: %w", err)
	}
	if !stat.IsDir() {
		return "", fmt.Errorf("host path %q is not a directory", abs)
	}
	return abs, nil
}

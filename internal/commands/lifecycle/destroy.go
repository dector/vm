package lifecycle

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"
	"golang.org/x/term"

	"vm/internal/backend"
	"vm/internal/info"
	"vm/internal/progress"
)

func NewDestroy(backends []backend.VmBackend) *cli.Command {
	const argsUsage = "<name>[@backend]"
	return &cli.Command{
		Name:      "destroy",
		Usage:     "Permanently delete a stopped SmolVM VM",
		ArgsUsage: argsUsage,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "force", Usage: "Skip confirmation (requires an explicit name@backend)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() != 1 {
				return fmt.Errorf("usage: vm destroy %s", argsUsage)
			}
			target := cmd.Args().First()
			force := cmd.Bool("force")
			if force && !strings.Contains(target, "@") {
				return fmt.Errorf("vm destroy --force requires an explicit name@backend")
			}
			instance, err := info.Lookup(ctx, backends, target)
			if err != nil {
				return err
			}
			if instance.Kind != backend.KindVM {
				return backend.CheckDestroy(instance.Instance, instance.Backend.Name())
			}
			b, ok := instance.Backend.(backend.DestroyBackend)
			if !ok {
				return fmt.Errorf("backend %q does not support vm destroy", instance.Backend.Name())
			}
			if err := backend.CheckDestroy(instance.Instance, b.Name()); err != nil {
				return err
			}
			qualified := instance.Name + "@" + b.Name()
			if !force {
				if err := confirmDestroy(cmd, qualified); err != nil {
					return err
				}
			}
			return progress.Run(ctx, "Destroying "+qualified, func() error {
				return b.Destroy(ctx, instance.InstanceDetails)
			})
		},
	}
}

func confirmDestroy(cmd *cli.Command, target string) error {
	in, inOK := cmd.Reader.(*os.File)
	out, outOK := cmd.ErrWriter.(*os.File)
	if !inOK || !outOK || !term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) {
		return fmt.Errorf("vm destroy requires a terminal for confirmation; use vm destroy --force %s for scripts", target)
	}
	if _, err := fmt.Fprintf(out, "Permanently delete %q? This can remove its disks and snapshots.\nType the exact target (%s) to confirm: ", target, target); err != nil {
		return err
	}
	input, err := bufio.NewReader(in).ReadString('\n')
	if err != nil || strings.TrimSuffix(strings.TrimSuffix(input, "\n"), "\r") != target {
		return fmt.Errorf("destroy cancelled: confirmation did not match %q", target)
	}
	return nil
}

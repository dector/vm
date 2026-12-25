package use

import (
	"context"
	"errors"
	"os"

	"github.com/urfave/cli/v3"
	"golang.org/x/term"

	"vm/internal/backend"
	"vm/internal/info"
	"vm/internal/progress"
)

func applyAI(ctx context.Context, cmd *cli.Command, instance info.Details) error {
	b, ok := instance.Backend.(backend.ExecBackend)
	if !ok || b.Name() != "smolvm" {
		return errors.New("+ai requires SmolVM")
	}
	if cmd.IsSet("user") {
		return errors.New("+ai uses the default guest user for boot setup; omit --user")
	}
	in, inOK := cmd.Reader.(*os.File)
	out, outOK := cmd.Writer.(*os.File)
	if !inOK || !outOK || !term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) {
		return errors.New("+ai requires an interactive terminal for pwkd setup")
	}

	// Pass the script as an argument so pwkd owns the terminal for its prompts.
	const setup = `export PATH="/usr/local/bin:$PATH${HOME:+:$HOME/.local/bin}"
if ! command -v oir >/dev/null; then
    echo 'Oir not found. Apply +seed or install Oir manually, then retry.' >&2
    exit 127
fi
oir i pwk --with pwkd && exec pwkd +init --boot`
	progress.Note(ctx, "Installing pwk and configuring pwkd for boot")
	terminal := &backend.Terminal{Stdin: in, Stdout: out, Stderr: cmd.ErrWriter}
	return b.Exec(ctx, instance.Name, terminal, "sh", "-c", setup)
}

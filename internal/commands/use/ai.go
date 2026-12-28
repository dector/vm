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
install_agents() (
    target=${HOME:?guest HOME is not set}/AGENTS.md
    if [ -e "$target" ] || [ -L "$target" ]; then
        printf 'Keeping existing %s\n' "$target"
        exit 0
    fi

    tmp=$(mktemp "${target}.XXXXXX") || exit
    trap 'rm -f -- "$tmp"' EXIT
    fetch_agents() {
        curl --silent --show-error --location --proto '=https' --proto-redir '=https' --max-time 30 \
            --output "$tmp" --write-out '%{http_code}' \
            "https://raw.githubusercontent.com/dector/skills/$1/rules/generic/AGENTS.md"
    }
    status=$(fetch_agents trunk) || status=unavailable
    if [ "$status" = 404 ]; then
        echo 'Global AGENTS.md not found on trunk; trying the recorded commit.'
        status=$(fetch_agents c906ef48c4ff474f06cfc76dd2625f828aec5b92) || status=unavailable
    fi
    if [ "$status" != 200 ] || [ ! -s "$tmp" ]; then
        printf 'Could not download global AGENTS.md (HTTP status: %s); retry +ai.\n' "$status" >&2
        exit 1
    fi

    # Publish the complete file without replacing an existing path.
    ln -T -- "$tmp" "$target" || exit
    printf 'Installed %s\n' "$target"
)
oir i pwk --with pwkd && install_agents && exec pwkd +init --boot`
	progress.Note(ctx, "Installing pwk and global agent instructions, then configuring pwkd for boot")
	terminal := &backend.Terminal{Stdin: in, Stdout: out, Stderr: cmd.ErrWriter}
	return b.Exec(ctx, instance.Name, terminal, "sh", "-c", setup)
}

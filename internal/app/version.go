package app

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/urfave/cli/v3"
)

var buildTime = "unknown"

func printVersion(_ context.Context, cmd *cli.Command) error {
	_, err := fmt.Fprintf(cmd.Writer, "dev · %s · %s\n", commitStamp(), buildTime)
	return err
}

func commitStamp() string {
	commit := "unknown"
	dirty := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				if setting.Value != "" {
					commit = setting.Value
				}
			case "vcs.modified":
				dirty = setting.Value == "true"
			}
		}
	}
	if dirty {
		commit += "+dirty"
	}
	return commit
}

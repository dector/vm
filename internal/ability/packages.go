package ability

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"vm/internal/backend"
	"vm/internal/progress"
)

// InstallPackages installs missing logical packages and exposes their expected commands as root inside the guest.
// Distro detection and installed-package queries do not require Bash.
func InstallPackages(ctx context.Context, b backend.RootCommandBackend, name string, packages []string, stdout, stderr io.Writer) error {
	system, err := DetectGuestSystem(ctx, b, name)
	if err != nil {
		return err
	}
	if err := installPackages(ctx, b, name, system, packages, stdout, stderr); err != nil {
		return err
	}

	// Debian ships fd as fdfind. Expose fd even if the package was already installed.
	if system.ID == "debian" && slices.Contains(packages, "fd-find") {
		const exposeFD = `command -v fd >/dev/null 2>&1 || {
    test -x /usr/bin/fdfind &&
    mkdir -p /usr/local/bin &&
    ln -sT /usr/bin/fdfind /usr/local/bin/fd
}`
		if err := b.RunRootCommand(ctx, name, stdout, stderr, "sh", "-c", exposeFD); err != nil {
			return fmt.Errorf("expose fdfind as fd: %w", err)
		}
	}
	return nil
}

func installPackages(ctx context.Context, b backend.RootCommandBackend, name string, system GuestSystem, packages []string, stdout, stderr io.Writer) error {
	mapped, err := system.MapPackages(packages)
	if err != nil {
		return err
	}

	var query, install []string
	switch system.PackageManager {
	case "apt-get":
		query = []string{"dpkg-query", "-W", `-f=${db:Status-Status}\t${Package}\n`}
		install = []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y"}
	case "dnf":
		query = []string{"rpm", "-qa", "--qf", `%{NAME}\n`}
		install = []string{"dnf", "install", "-y"}
	case "apk":
		query = []string{"apk", "info"}
		install = []string{"apk", "add", "--no-cache"}
	default:
		return fmt.Errorf("unsupported package manager %q", system.PackageManager)
	}

	out, err := progress.Value(ctx, "Checking installed packages", func() ([]byte, error) {
		return b.CommandOutput(ctx, name, query...)
	})
	if err != nil {
		return fmt.Errorf("query installed packages with %s: %w", query[0], err)
	}
	installed := installedPackageNames(system.PackageManager, string(out))
	var missing []string
	for _, pkg := range mapped {
		if installed[pkg.Install] || slices.ContainsFunc(pkg.InstalledAlternatives, func(alt string) bool { return installed[alt] }) {
			continue
		}
		missing = append(missing, pkg.Install)
		installed[pkg.Install] = true // Queue each package at most once.
	}
	if len(missing) == 0 {
		return nil
	}

	if system.PackageManager == "apt-get" {
		progress.Note(ctx, "Refreshing package lists")
		if err := b.RunRootCommand(ctx, name, stdout, stderr, "apt-get", "update"); err != nil {
			return fmt.Errorf("refresh apt package lists: %w", err)
		}
	}
	progress.Note(ctx, "Installing "+strings.Join(missing, ", "))
	if err := b.RunRootCommand(ctx, name, stdout, stderr, append(install, missing...)...); err != nil {
		return fmt.Errorf("install packages with %s: %w", system.PackageManager, err)
	}
	return nil
}

func installedPackageNames(manager, output string) map[string]bool {
	installed := make(map[string]bool)
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if manager == "apt-get" {
			// dpkg also lists packages that were removed but retain config files.
			status, name, _ := strings.Cut(line, "\t")
			if status != "installed" {
				continue
			}
			line = name
		}
		if line != "" {
			installed[line] = true
		}
	}
	return installed
}

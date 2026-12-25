package ability

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"vm/internal/backend"
	"vm/internal/progress"
)

// GuestSystem describes a supported distro and its package manager.
type GuestSystem struct {
	ID             string
	PackageManager string
}

// PackageMapping gives the package to install and any alternatives that count
// as satisfied if they are already installed.
type PackageMapping struct {
	Install               string
	InstalledAlternatives []string
}

var supportedSystems = map[string]struct {
	manager  string
	packages map[string]PackageMapping
}{
	"alpine": {
		manager: "apk",
		packages: map[string]PackageMapping{
			"bash":            {Install: "bash"},
			"curl":            {Install: "curl"},
			"tar":             {Install: "tar"},
			"gzip":            {Install: "gzip"},
			"ca-certificates": {Install: "ca-certificates"},
			"git":             {Install: "git"},
			"vim":             {Install: "vim"},
			"rsync":           {Install: "rsync"},
			"unzip":           {Install: "unzip"},
			"git-lfs":         {Install: "git-lfs"},
			"ripgrep":         {Install: "ripgrep"},
			"fd-find":         {Install: "fd"},
			"vulkan-tools":    {Install: "vulkan-tools"},
			"vulkan-virtio":   {Install: "mesa-vulkan-virtio"},
		},
	},
	"debian": {
		manager: "apt-get",
		packages: map[string]PackageMapping{
			"bash":            {Install: "bash"},
			"curl":            {Install: "curl"},
			"tar":             {Install: "tar"},
			"gzip":            {Install: "gzip"},
			"ca-certificates": {Install: "ca-certificates"},
			"git":             {Install: "git"},
			"vim":             {Install: "vim"},
			"rsync":           {Install: "rsync"},
			"unzip":           {Install: "unzip"},
			"git-lfs":         {Install: "git-lfs"},
			"ripgrep":         {Install: "ripgrep"},
			"fd-find":         {Install: "fd-find"},
			"vulkan-tools":    {Install: "vulkan-tools"},
			"vulkan-virtio":   {Install: "mesa-vulkan-drivers"},
			"vulkan-native":   {Install: "mesa-vulkan-drivers"},
		},
	},
	"fedora": {
		manager: "dnf",
		packages: map[string]PackageMapping{
			"bash":            {Install: "bash"},
			"curl":            {Install: "curl-minimal", InstalledAlternatives: []string{"curl"}},
			"tar":             {Install: "tar"},
			"gzip":            {Install: "gzip"},
			"ca-certificates": {Install: "ca-certificates"},
			"git":             {Install: "git"},
			"vim":             {Install: "vim-enhanced"},
			"rsync":           {Install: "rsync"},
			"unzip":           {Install: "unzip"},
			"git-lfs":         {Install: "git-lfs"},
			"ripgrep":         {Install: "ripgrep"},
			"fd-find":         {Install: "fd-find"},
			"vulkan-tools":    {Install: "vulkan-tools"},
			"vulkan-virtio":   {Install: "mesa-vulkan-drivers"},
			"vulkan-native":   {Install: "mesa-vulkan-drivers"},
		},
	},
}

const readOSRelease = `if [ -e /etc/os-release ] || [ -L /etc/os-release ]; then
    exec cat /etc/os-release
fi
exec cat /usr/lib/os-release`

// DetectGuestSystem reads os-release in the guest and checks that the
// expected package manager is available. It does not install anything.
func DetectGuestSystem(ctx context.Context, b backend.OutputBackend, name string) (GuestSystem, error) {
	done := progress.Slow(ctx, "Detecting guest system")
	defer done()
	out, err := b.CommandOutput(ctx, name, "sh", "-c", readOSRelease)
	if err != nil {
		return GuestSystem{}, fmt.Errorf("read guest os-release: %w", err)
	}
	id, err := osReleaseID(string(out))
	if err != nil {
		return GuestSystem{}, err
	}
	config, ok := supportedSystems[id]
	if !ok {
		return GuestSystem{}, fmt.Errorf("unsupported guest distro %q (supported: alpine, debian, fedora)", id)
	}
	if _, err := b.CommandOutput(ctx, name, "sh", "-c", `command -v "$1" >/dev/null`, "sh", config.manager); err != nil {
		return GuestSystem{}, fmt.Errorf("check for %s in %s guest: %w", config.manager, id, err)
	}
	return GuestSystem{ID: id, PackageManager: config.manager}, nil
}

// MapPackages resolves logical names in order without querying installed packages.
func (s GuestSystem) MapPackages(names []string) ([]PackageMapping, error) {
	config, ok := supportedSystems[s.ID]
	if !ok {
		return nil, fmt.Errorf("unsupported guest distro %q", s.ID)
	}
	mapped := make([]PackageMapping, 0, len(names))
	for _, name := range names {
		pkg, ok := config.packages[name]
		if !ok {
			return nil, fmt.Errorf("no package mapping for %q on %s", name, s.ID)
		}
		pkg.InstalledAlternatives = slices.Clone(pkg.InstalledAlternatives)
		mapped = append(mapped, pkg)
	}
	return mapped, nil
}

var osIDPattern = regexp.MustCompile(`^[a-z0-9._-]+$`)

func osReleaseID(text string) (string, error) {
	var id string
	for line := range strings.SplitSeq(text, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || key != "ID" {
			continue
		}
		id = strings.TrimSpace(value)
	}
	if len(id) >= 2 && (id[0] == '"' || id[0] == '\'') && id[len(id)-1] == id[0] {
		id = id[1 : len(id)-1]
	}
	if !osIDPattern.MatchString(id) {
		return "", fmt.Errorf("guest os-release has no valid ID")
	}
	return id, nil
}

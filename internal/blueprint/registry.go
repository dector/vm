package blueprint

import (
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dector/kdly"

	"vm/internal/backend"
)

const version = "0.1.0"

//go:embed defaults.kdl
var defaultsKDL string

type Blueprint struct {
	Kind string
	backend.CreateDefaults
	Abilities []AbilityDirective
}

// AbilityDirective enables or disables a catalog ability during creation.
type AbilityDirective struct {
	Name    string
	Enabled bool
}

type Registry map[string]Blueprint

// Select uses the only blueprint when no name is given and the choice is unambiguous.
func (r Registry) Select(name string) (Blueprint, error) {
	if name == "" {
		if len(r) == 1 {
			for _, bp := range r {
				return bp, nil
			}
		}
		return Blueprint{}, fmt.Errorf("select a blueprint with --name (available: %s)", r.names())
	}
	if bp, ok := r[name]; ok {
		return bp, nil
	}
	return Blueprint{}, fmt.Errorf("unknown blueprint %q (available: %s)", name, r.names())
}

func (r Registry) names() string {
	return strings.Join(slices.Sorted(maps.Keys(r)), ", ")
}

// DefaultImage resolves a backend's image from the embedded registry.
func DefaultImage(kind string) (string, error) {
	registry, err := parse(defaultsKDL)
	if err != nil {
		return "", fmt.Errorf("embedded blueprints: %w", err)
	}
	bp, ok := registry[kind]
	if !ok || bp.Kind != kind || bp.Image == "" {
		return "", fmt.Errorf("no built-in image for backend %q", kind)
	}
	return bp.Image, nil
}

func parse(input string) (Registry, error) {
	doc, err := kdly.NewParser().WithAllowDuplicateProperties().WithNoTypeAnnotations().Parse(input)
	if err != nil {
		return nil, err
	}
	registry := make(Registry)
	seenVersion := false
	for _, node := range doc.Nodes {
		switch node.Name {
		case "v":
			if seenVersion || len(node.Properties) != 0 || !hasStringArgument(node) {
				return nil, errors.New("expected one v node with a single version string")
			}
			if got := node.Arguments[0].Value; got != version {
				return nil, fmt.Errorf("unsupported blueprint version %q (expected %s)", got, version)
			}
			seenVersion = true
		case "blueprint":
			name, bp, err := parseBlueprint(node)
			if err != nil {
				return nil, err
			}
			if _, ok := registry[name]; ok {
				return nil, fmt.Errorf("duplicate blueprint %q", name)
			}
			registry[name] = bp
		default:
			return nil, fmt.Errorf("unknown registry node %q", node.Name)
		}
	}
	if !seenVersion {
		return nil, errors.New("missing blueprint version (v)")
	}
	if len(registry) == 0 {
		return nil, errors.New("registry must contain at least one blueprint")
	}
	return registry, nil
}

func parseBlueprint(node kdly.Node) (string, Blueprint, error) {
	if len(node.Arguments) != 1 || !nonemptyString(node.Arguments[0]) ||
		len(node.Properties) != 1 || node.Properties[0].Key != "kind" || !nonemptyString(node.Properties[0].Value) {
		return "", Blueprint{}, errors.New("blueprint requires one non-empty name and a kind property")
	}
	name := node.Arguments[0].Value
	bp := Blueprint{Kind: node.Properties[0].Value.Value}
	for _, child := range node.Children {
		switch child.Name {
		case "image":
			if bp.Image != "" || len(child.Properties) != 0 || !hasStringArgument(child) {
				return "", Blueprint{}, fmt.Errorf("blueprint %q: expected at most one image node with a single non-empty string", name)
			}
			bp.Image = child.Arguments[0].Value
		case "use", "unuse":
			if len(child.Properties) != 0 || !hasStringArgument(child) {
				return "", Blueprint{}, fmt.Errorf("blueprint %q: %s requires a single non-empty ability name", name, child.Name)
			}
			bp.Abilities = append(bp.Abilities, AbilityDirective{Name: child.Arguments[0].Value, Enabled: child.Name == "use"})
		default:
			return "", Blueprint{}, fmt.Errorf("blueprint %q: unknown setting %q", name, child.Name)
		}
	}
	return name, bp, nil
}

func hasStringArgument(node kdly.Node) bool {
	return len(node.Arguments) == 1 && len(node.Children) == 0 && nonemptyString(node.Arguments[0])
}

func nonemptyString(value kdly.Value) bool {
	return value.Type == kdly.ValueTypeString && strings.TrimSpace(value.Value) != ""
}

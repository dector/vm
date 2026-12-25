package ability

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

func (c Catalog) validateDependencies() error {
	checked := make(map[string]bool)
	var path []string
	var visit func(string) error
	visit = func(name string) error {
		if checked[name] {
			return nil
		}
		if i := slices.Index(path, name); i >= 0 {
			return fmt.Errorf("ability dependency cycle: %s -> %s", strings.Join(path[i:], " -> "), name)
		}
		path = append(path, name)
		for _, dep := range c.Abilities[name].Dependencies {
			if _, ok := c.Abilities[dep.Name]; !ok {
				return fmt.Errorf("ability %q depends on unknown ability %q", name, dep.Name)
			}
			if err := visit(dep.Name); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		checked[name] = true
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(c.Abilities)) {
		if err := visit(name); err != nil {
			return err
		}
	}
	return nil
}

// Selection describes the abilities requested for a single operation.
type Selection struct {
	Catalog         Catalog
	Roots           []string
	Disabled        map[string]bool
	InstallOptional bool
}

// Run checks each selected ability, then applies it after its dependencies.
// A nil apply performs a dry run. A nil warnings writer suppresses warnings.
func (s Selection) Run(ctx context.Context, check, apply func(Ability) error, warnings io.Writer) error {
	results := make(map[string]error)
	var visit func(string) error
	visit = func(name string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err, ok := results[name]; ok {
			return err
		}
		err := s.runAbility(ctx, name, check, apply, visit, warnings)
		results[name] = err
		return err
	}
	for _, root := range s.Roots {
		if err := visit(root); err != nil {
			return fmt.Errorf("ability %q: %w", root, err)
		}
	}
	return ctx.Err()
}

func (s Selection) runAbility(ctx context.Context, name string, check, apply func(Ability) error, visit func(string) error, warnings io.Writer) error {
	if s.Disabled[name] {
		return fmt.Errorf("explicitly disabled")
	}
	selected, ok := s.Catalog.Abilities[name]
	if !ok {
		return fmt.Errorf("unknown ability")
	}
	if check != nil {
		if err := check(selected); err != nil {
			return err
		}
	}
	for _, dep := range selected.Dependencies {
		if dep.Kind == Optional && !s.InstallOptional && !s.Disabled[dep.Name] {
			continue
		}
		err := visit(dep.Name)
		if canceled := ctx.Err(); canceled != nil {
			return canceled
		}
		if err == nil {
			continue
		}
		if dep.Kind == Require {
			return fmt.Errorf("required dependency %q: %w", dep.Name, err)
		}
		if warnings != nil {
			kind := "optional"
			if dep.Kind == Recommend {
				kind = "recommended"
			}
			fmt.Fprintf(warnings, "Warning: ability %q: %s dependency %q: %v\n", name, kind, dep.Name, err)
		}
	}
	if apply != nil {
		return apply(selected)
	}
	return nil
}

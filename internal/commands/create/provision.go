package create

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"vm/internal/ability"
	"vm/internal/backend"
	"vm/internal/blueprint"
)

type abilityPlan struct {
	catalog  ability.Catalog
	selected []ability.Ability
}

func selectAbilities(bp blueprint.Blueprint, enable, disable []string) (abilityPlan, error) {
	catalog, err := ability.LoadCatalog()
	if err != nil {
		return abilityPlan{}, err
	}
	plan := abilityPlan{catalog: catalog}
	var order []string
	enabled := make(map[string]bool)
	set := func(name string, value bool) error {
		if _, ok := catalog.Abilities[name]; !ok {
			return fmt.Errorf("unknown ability %q", name)
		}
		if value && !slices.Contains(order, name) {
			order = append(order, name)
		}
		enabled[name] = value
		return nil
	}
	if err := set("seed", true); err != nil {
		return abilityPlan{}, err
	}
	for _, directive := range bp.Abilities {
		if err := set(directive.Name, directive.Enabled); err != nil {
			return abilityPlan{}, fmt.Errorf("blueprint: %w", err)
		}
	}
	cliEnabled := make(map[string]bool)
	for _, name := range enable {
		if err := set(name, true); err != nil {
			return abilityPlan{}, fmt.Errorf("--use: %w", err)
		}
		cliEnabled[name] = true
	}
	for _, name := range disable {
		if cliEnabled[name] {
			return abilityPlan{}, fmt.Errorf("ability %q cannot be both --use and --unuse", name)
		}
		if err := set(name, false); err != nil {
			return abilityPlan{}, fmt.Errorf("--unuse: %w", err)
		}
	}
	for _, name := range order {
		if enabled[name] {
			plan.selected = append(plan.selected, catalog.Abilities[name])
		}
	}
	return plan, nil
}

func (p abilityPlan) checkBackend(b backend.VmBackend) error {
	for _, selected := range p.selected {
		if err := p.catalog.CheckBackend(b, selected); err != nil {
			return fmt.Errorf("ability %q: %w", selected.Name, err)
		}
	}
	return nil
}

func (p abilityPlan) provision(ctx context.Context, b backend.LifecycleBackend, name string, keepRunning bool, stdout, stderr io.Writer) (err error) {
	if !keepRunning {
		defer func() {
			// Attempt to restore the requested stopped state even if installation failed or was canceled.
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer cancel()
			if stopErr := b.Stop(stopCtx, name); stopErr != nil {
				err = errors.Join(err, fmt.Errorf("could not stop VM after provisioning: %w", stopErr))
			}
		}()
	}
	// The VM can be running before its guest command service is ready.
	if guest, ok := b.(backend.OutputBackend); ok {
		if err := waitForGuest(ctx, guest, name); err != nil {
			return err
		}
	}
	for _, selected := range p.selected {
		if err := p.catalog.Apply(ctx, b, name, "", selected, stdout, stderr); err != nil {
			return fmt.Errorf("ability %q: %w", selected.Name, err)
		}
	}
	return nil
}

func waitForGuest(ctx context.Context, b backend.OutputBackend, name string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		_, err := b.CommandOutput(ctx, name, "sh", "-c", ":")
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("guest did not become ready: %w", errors.Join(ctx.Err(), err))
		case <-ticker.C:
		}
	}
}

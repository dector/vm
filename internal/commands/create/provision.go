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
	selection ability.Selection
	preflight map[string]error
	sharesGPU bool
}

func selectAbilities(bp blueprint.Blueprint, enable, disable []string, installOptional bool) (abilityPlan, error) {
	catalog, err := ability.LoadCatalog()
	if err != nil {
		return abilityPlan{}, err
	}
	plan := abilityPlan{
		selection: ability.Selection{
			Catalog: catalog, Disabled: make(map[string]bool), InstallOptional: installOptional,
		},
		preflight: make(map[string]error),
	}
	var order []string
	set := func(name string, value bool) error {
		if _, ok := catalog.Abilities[name]; !ok {
			return fmt.Errorf("unknown ability %q", name)
		}
		if value && !slices.Contains(order, name) {
			order = append(order, name)
		}
		if value {
			delete(plan.selection.Disabled, name)
		} else {
			plan.selection.Disabled[name] = true
		}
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
		if !plan.selection.Disabled[name] {
			plan.selection.Roots = append(plan.selection.Roots, name)
		}
	}
	return plan, nil
}

func (p *abilityPlan) checkBackend(ctx context.Context, b backend.VmBackend) error {
	check := func(selected ability.Ability) error {
		err := p.selection.Catalog.CheckBackend(b, selected)
		if err == nil && selected.ShareGPU {
			if gpuErr := ability.CheckGPU(ctx, b.(backend.GPUBackend)); gpuErr != nil {
				err = fmt.Errorf("GPU preflight: %w", gpuErr)
			}
		}
		p.preflight[selected.Name] = err
		return err
	}
	ready := func(selected ability.Ability) error {
		p.sharesGPU = p.sharesGPU || selected.ShareGPU
		return nil
	}
	return p.selection.Run(ctx, check, ready, nil)
}

func (p abilityPlan) provision(ctx context.Context, b backend.LifecycleBackend, name string, keepRunning bool, stdout, stderr io.Writer) (err error) {
	var gpuErr error
	check := func(selected ability.Ability) error {
		if err := p.preflight[selected.Name]; err != nil {
			return err
		}
		if selected.ShareGPU {
			return gpuErr
		}
		return nil
	}
	if p.sharesGPU {
		// GPU configuration must happen before the first boot. Check whether a
		// configuration failure is fatal before we start provisioning the guest.
		gpuErr = ability.ConfigureGPU(ctx, b.(backend.GPUBackend), name)
		if gpuErr != nil {
			if err := p.selection.Run(ctx, check, nil, nil); err != nil {
				return err
			}
		} else {
			defer func() {
				if err != nil {
					err = fmt.Errorf("GPU is configured but setup did not finish: %w", err)
				}
			}()
		}
	}
	if !keepRunning {
		defer func() {
			// Attempt to restore the requested stopped state even if installation failed or was canceled.
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer cancel()
			if stopErr := backend.Stop(stopCtx, b, name); stopErr != nil {
				err = errors.Join(err, fmt.Errorf("could not stop VM after provisioning: %w", stopErr))
			}
		}()
	}
	if err := backend.Start(ctx, b, name); err != nil {
		return fmt.Errorf("start VM: %w", err)
	}
	if len(p.selection.Roots) == 0 {
		return nil
	}
	if guest, ok := b.(backend.OutputBackend); ok {
		if err := ability.WaitForGuest(ctx, guest, name); err != nil {
			return err
		}
	}
	return p.selection.Run(ctx, check, func(selected ability.Ability) error {
		return p.selection.Catalog.Apply(ctx, b, name, "", selected, stdout, stderr)
	}, stderr)
}

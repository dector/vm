package ability

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/dector/kdly"
)

//go:embed abilities.kdl
var builtinKDL string

type Catalog struct {
	Recipes   map[string]Recipe
	Abilities map[string]Ability
}

type Recipe struct {
	Name  string
	Steps []Step
}

type Ability struct {
	Name         string
	RecipeNames  []string
	Dependencies []Dependency
	ShareGPU     bool
}

type DependencyKind string

const (
	Require   DependencyKind = "require"
	Recommend DependencyKind = "recommend"
	Optional  DependencyKind = "optional"
)

type Dependency struct {
	Name string
	Kind DependencyKind
}

type StepKind string

const (
	StepCurlBash   StepKind = "curlbash"
	StepInstall    StepKind = "install"
	StepOirInstall StepKind = "oir-install"
)

type Step struct {
	Kind     StepKind
	Source   string
	Packages []string
	OirTool  string
}

// LoadCatalog parses the embedded definitions without running any recipes.
func LoadCatalog() (Catalog, error) {
	catalog, err := parseCatalog(builtinKDL)
	if err != nil {
		return Catalog{}, fmt.Errorf("abilities.kdl: %w", err)
	}
	return catalog, nil
}

func parseCatalog(input string) (Catalog, error) {
	doc, err := kdly.NewParser().WithAllowDuplicateProperties().WithNoTypeAnnotations().Parse(input)
	if err != nil {
		return Catalog{}, err
	}
	catalog := Catalog{
		Recipes:   make(map[string]Recipe),
		Abilities: make(map[string]Ability),
	}
	for _, node := range doc.Nodes {
		if node.Name != "recipe" && node.Name != "ability" {
			return Catalog{}, fmt.Errorf("unknown catalog node %q", node.Name)
		}
		if len(node.Arguments) != 1 || !nonemptyString(node.Arguments[0]) || len(node.Properties) != 0 {
			return Catalog{}, fmt.Errorf("%s must have one non-empty string name and no properties", node.Name)
		}
		name := node.Arguments[0].Value
		switch node.Name {
		case "recipe":
			if _, ok := catalog.Recipes[name]; ok {
				return Catalog{}, fmt.Errorf("duplicate recipe %q", name)
			}
			recipe, err := parseRecipe(name, node.Children)
			if err != nil {
				return Catalog{}, err
			}
			catalog.Recipes[name] = recipe
		case "ability":
			if _, ok := catalog.Abilities[name]; ok {
				return Catalog{}, fmt.Errorf("duplicate ability %q", name)
			}
			ability, err := parseAbility(name, node.Children)
			if err != nil {
				return Catalog{}, err
			}
			catalog.Abilities[name] = ability
		}
	}

	for _, ability := range catalog.Abilities {
		for _, recipe := range ability.RecipeNames {
			if _, ok := catalog.Recipes[recipe]; !ok {
				return Catalog{}, fmt.Errorf("ability %q references unknown recipe %q", ability.Name, recipe)
			}
		}
	}
	if err := catalog.validateDependencies(); err != nil {
		return Catalog{}, err
	}
	return catalog, nil
}

func parseRecipe(name string, nodes []kdly.Node) (Recipe, error) {
	recipe := Recipe{Name: name}
	for _, node := range nodes {
		switch StepKind(node.Name) {
		case StepCurlBash:
			if len(node.Arguments) != 1 || !nonemptyString(node.Arguments[0]) || len(node.Properties) != 0 || len(node.Children) != 0 {
				return Recipe{}, fmt.Errorf("recipe %q: curlbash requires one non-empty source string and no properties or children", name)
			}
			recipe.Steps = append(recipe.Steps, Step{Kind: StepCurlBash, Source: node.Arguments[0].Value})
		case StepInstall:
			if len(node.Arguments) != 0 || len(node.Children) != 0 || len(node.Properties) != 1 ||
				node.Properties[0].Key != "pkg" || !nonemptyString(node.Properties[0].Value) {
				return Recipe{}, fmt.Errorf("recipe %q: install requires a non-empty pkg property and no arguments or children", name)
			}
			packages := strings.Fields(node.Properties[0].Value.Value)
			recipe.Steps = append(recipe.Steps, Step{Kind: StepInstall, Packages: packages})
		case StepOirInstall:
			if len(node.Arguments) != 1 || !nonemptyString(node.Arguments[0]) ||
				strings.HasPrefix(node.Arguments[0].Value, "-") || strings.ContainsRune(node.Arguments[0].Value, 0) ||
				len(node.Properties) != 0 || len(node.Children) != 0 {
				return Recipe{}, fmt.Errorf("recipe %q: oir-install requires one tool name and no properties or children", name)
			}
			recipe.Steps = append(recipe.Steps, Step{Kind: StepOirInstall, OirTool: node.Arguments[0].Value})
		default:
			return Recipe{}, fmt.Errorf("recipe %q: unknown step %q", name, node.Name)
		}
	}
	return recipe, nil
}

func parseAbility(name string, nodes []kdly.Node) (Ability, error) {
	ability := Ability{Name: name}
	seenDeps := make(map[string]bool)
	for _, node := range nodes {
		if node.Name == "depends" {
			dep, err := parseDependency(node)
			if err != nil {
				return Ability{}, fmt.Errorf("ability %q: %w", name, err)
			}
			if seenDeps[dep.Name] {
				return Ability{}, fmt.Errorf("ability %q: duplicate dependency %q", name, dep.Name)
			}
			seenDeps[dep.Name] = true
			ability.Dependencies = append(ability.Dependencies, dep)
			continue
		}
		if node.Name == "share-gpu" {
			if ability.ShareGPU || len(node.Arguments) != 0 || len(node.Properties) != 0 || len(node.Children) != 0 {
				return Ability{}, fmt.Errorf("ability %q: share-gpu can appear once and takes no arguments, properties or children", name)
			}
			ability.ShareGPU = true
			continue
		}
		if node.Name != "use" {
			return Ability{}, fmt.Errorf("ability %q: unknown node %q", name, node.Name)
		}
		if len(node.Arguments) != 0 || len(node.Children) != 0 || len(node.Properties) != 1 ||
			node.Properties[0].Key != "recipe" || !nonemptyString(node.Properties[0].Value) {
			return Ability{}, fmt.Errorf("ability %q: use requires a non-empty recipe property and no arguments or children", name)
		}
		ability.RecipeNames = append(ability.RecipeNames, node.Properties[0].Value.Value)
	}
	return ability, nil
}

func parseDependency(node kdly.Node) (Dependency, error) {
	var dep Dependency
	if len(node.Arguments) != 0 || len(node.Children) != 0 || len(node.Properties) != 2 {
		return dep, fmt.Errorf("depends requires on and as properties and no arguments or children")
	}
	for _, prop := range node.Properties {
		if !nonemptyString(prop.Value) {
			return dep, fmt.Errorf("depends property %q must be a non-empty string", prop.Key)
		}
		switch prop.Key {
		case "on":
			dep.Name = prop.Value.Value
		case "as":
			dep.Kind = DependencyKind(prop.Value.Value)
		default:
			return dep, fmt.Errorf("unknown depends property %q", prop.Key)
		}
	}
	if dep.Name == "" || dep.Kind == "" {
		return dep, fmt.Errorf("depends requires one on property and one as property")
	}
	switch dep.Kind {
	case Require, Recommend, Optional:
		return dep, nil
	default:
		return dep, fmt.Errorf("unknown dependency kind %q; expected require, recommend, or optional", dep.Kind)
	}
}

func nonemptyString(value kdly.Value) bool {
	return value.Type == kdly.ValueTypeString && strings.TrimSpace(value.Value) != ""
}

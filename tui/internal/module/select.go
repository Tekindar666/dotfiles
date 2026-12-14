package module

import (
	"fmt"
	"slices"
	"sort"
)

type Selection struct {
	Picked  []string
	Enabled map[string]bool
	// RequiredBy names a module that pulls in an enabled module that was not picked.
	RequiredBy map[string]string
	// Order lists enabled modules with requirements first, then alphabetically.
	Order []string
}

// Resolve expands picked modules with core and their requires closure.
func Resolve(mods []*Module, platform string, picked []string) (Selection, error) {
	byName := ByName(mods)
	sel := Selection{Enabled: map[string]bool{}, RequiredBy: map[string]string{}}
	for _, name := range picked {
		m := byName[name]
		if m == nil {
			return sel, fmt.Errorf("unknown module %q", name)
		}
		if !m.Available(platform) {
			return sel, fmt.Errorf("module %s is not available on %s", name, platform)
		}
		if !slices.Contains(sel.Picked, name) {
			sel.Picked = append(sel.Picked, name)
		}
	}
	sort.Strings(sel.Picked)

	var enable func(name, by string)
	enable = func(name, by string) {
		if sel.Enabled[name] {
			return
		}
		sel.Enabled[name] = true
		if by != "" && !slices.Contains(sel.Picked, name) {
			sel.RequiredBy[name] = by
		}
		for _, r := range byName[name].Requires {
			enable(r, name)
		}
	}
	enable(Core, "")
	for _, name := range sel.Picked {
		enable(name, "")
	}

	visited := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if visited[name] {
			return
		}
		visited[name] = true
		reqs := slices.Clone(byName[name].Requires)
		sort.Strings(reqs)
		for _, r := range reqs {
			visit(r)
		}
		sel.Order = append(sel.Order, name)
	}
	visit(Core)
	for _, m := range mods {
		if sel.Enabled[m.Name] {
			visit(m.Name)
		}
	}
	return sel, nil
}

// AvailableNames lists modules available on platform.
func AvailableNames(mods []*Module, platform string) []string {
	var names []string
	for _, m := range mods {
		if m.Available(platform) {
			names = append(names, m.Name)
		}
	}
	return names
}

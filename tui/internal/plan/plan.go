package plan

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"time"

	"github.com/Tekindar666/dotfiles/tui/internal/link"
	"github.com/Tekindar666/dotfiles/tui/internal/module"
	"github.com/Tekindar666/dotfiles/tui/internal/pkg"
	"github.com/Tekindar666/dotfiles/tui/internal/state"
	"github.com/Tekindar666/dotfiles/tui/internal/step"
)

func DetectPlatform() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "macos", nil
	case "linux":
		if _, err := os.Stat("/etc/arch-release"); err == nil {
			return "arch", nil
		}
		return "", errors.New("unsupported Linux: only Arch Linux (/etc/arch-release) is supported")
	}
	return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
}

// Env is everything known about this machine and repo before a selection is made.
type Env struct {
	Repo         string
	Home         string
	Platform     string
	Modules      []*module.Module
	Links        map[string][]link.Link
	Host         pkg.Host
	Pkgs         pkg.Status
	SkipPackages bool
}

func Load(repo, home, platform string, skipPackages bool) (*Env, error) {
	mods, err := module.Load(repo)
	if err != nil {
		return nil, err
	}
	links, err := module.AllLinks(mods, platform, home)
	if err != nil {
		return nil, err
	}
	host := pkg.DetectHost()
	return &Env{
		Repo:         repo,
		Home:         home,
		Platform:     platform,
		Modules:      mods,
		Links:        links,
		Host:         host,
		Pkgs:         pkg.Query(platform, host),
		SkipPackages: skipPackages,
	}, nil
}

func (e *Env) status(l link.Link) link.Status {
	return link.Inspect(e.Home, e.Repo, l.Target, l.Source)
}

// Preselect lists available modules with any target already linked into the repo.
func (e *Env) Preselect() []string {
	var picked []string
	for _, m := range e.Modules {
		for _, l := range e.Links[m.Name] {
			if st := e.status(l).State; st == link.OK || st == link.Old {
				picked = append(picked, m.Name)
				break
			}
		}
	}
	return picked
}

// InitialPicks returns saved picks (dropping modules no longer available) or the first-run preselection.
func (e *Env) InitialPicks() ([]string, error) {
	saved, found, err := state.Load(e.Home)
	if err != nil {
		return nil, err
	}
	if !found {
		return e.Preselect(), nil
	}
	available := module.AvailableNames(e.Modules, e.Platform)
	var picked []string
	for _, name := range saved {
		if slices.Contains(available, name) {
			picked = append(picked, name)
		}
	}
	return picked, nil
}

// LinkState summarizes a module's link targets as its worst state.
func (e *Env) LinkState(name string) string {
	rank := map[link.State]int{link.OK: 0, link.Missing: 1, link.Old: 2, link.Conflict: 3}
	worst := ""
	for _, l := range e.Links[name] {
		st := e.status(l).State
		if worst == "" || rank[st] > rank[link.State(worst)] {
			worst = string(st)
		}
	}
	if worst == "" {
		return "-"
	}
	return worst
}

type Plan struct {
	Selection module.Selection
	Packages  []string
	Actions   []link.Action
	Steps     []step.Step
}

func (e *Env) Build(picked []string) (Plan, error) {
	sel, err := module.Resolve(e.Modules, e.Platform, picked)
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Selection: sel}
	byName := module.ByName(e.Modules)
	var enabledMods []*module.Module
	for _, name := range sel.Order {
		enabledMods = append(enabledMods, byName[name])
	}
	if !e.SkipPackages {
		if p.Packages, err = pkg.Commands(e.Platform, enabledMods, e.Pkgs, e.Host); err != nil {
			return Plan{}, err
		}
	}
	var enabled, disabled []link.Link
	for _, m := range e.Modules {
		if sel.Enabled[m.Name] {
			enabled = append(enabled, e.Links[m.Name]...)
		} else {
			disabled = append(disabled, e.Links[m.Name]...)
		}
	}
	p.Actions = link.Plan(e.Home, e.Repo, enabled, disabled, time.Now())
	for _, m := range enabledMods {
		paths, err := m.Steps()
		if err != nil {
			return Plan{}, err
		}
		for _, path := range paths {
			p.Steps = append(p.Steps, step.Step{Module: m.Name, ModuleDir: m.Dir, Path: path})
		}
	}
	return p, nil
}

func (p Plan) Lines() []string {
	var lines []string
	for _, c := range p.Packages {
		lines = append(lines, "package "+c)
	}
	for _, a := range p.Actions {
		lines = append(lines, a.String())
	}
	for _, s := range p.Steps {
		lines = append(lines, s.String())
	}
	return lines
}

func (e *Env) stepEnv(dryRun bool) step.Env {
	return step.Env{Repo: e.Repo, Home: e.Home, Platform: e.Platform, DryRun: dryRun}
}

// DryRun runs the steps with DRY_RUN=1 and changes nothing else.
func (e *Env) DryRun(p Plan, out io.Writer) error {
	for _, s := range p.Steps {
		fmt.Fprintln(out, "==> "+s.String()+" (dry run)")
		if err := step.Run(s, e.stepEnv(true)); err != nil {
			return fmt.Errorf("%s failed: %w", s, err)
		}
	}
	return nil
}

// Apply runs packages, links and steps in order, then saves the picked modules.
func (e *Env) Apply(p Plan, out io.Writer) error {
	for _, c := range p.Packages {
		fmt.Fprintln(out, "==> package "+c)
		if err := pkg.Run(c); err != nil {
			return fmt.Errorf("package command failed: %s: %w", c, err)
		}
	}
	for _, a := range p.Actions {
		fmt.Fprintln(out, "==> "+a.String())
		if err := link.Apply(a); err != nil {
			return fmt.Errorf("%s failed: %w", a, err)
		}
	}
	for _, s := range p.Steps {
		fmt.Fprintln(out, "==> "+s.String())
		if err := step.Run(s, e.stepEnv(false)); err != nil {
			return fmt.Errorf("%s failed: %w", s, err)
		}
	}
	if err := state.Save(e.Home, p.Selection.Picked); err != nil {
		return fmt.Errorf("saving state: %w", err)
	}
	fmt.Fprintln(out, "==> saved "+state.Path(e.Home))
	return nil
}

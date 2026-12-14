package module

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

const Core = "core"

var Platforms = []string{"macos", "arch"}

type Packages struct {
	Brew   []string `toml:"brew"`
	Cask   []string `toml:"cask"`
	Pacman []string `toml:"pacman"`
	AUR    []string `toml:"aur"`
}

type ExtraLink struct {
	Source   string `toml:"source"`
	Target   string `toml:"target"`
	Platform string `toml:"platform"`
}

type Module struct {
	Name        string      `toml:"-"`
	Dir         string      `toml:"-"`
	Description string      `toml:"description"`
	Platforms   []string    `toml:"platforms"`
	Requires    []string    `toml:"requires"`
	Link        string      `toml:"link"`
	Packages    Packages    `toml:"packages"`
	ExtraLinks  []ExtraLink `toml:"extra_link"`
}

func (m *Module) Available(platform string) bool {
	return len(m.Platforms) == 0 || slices.Contains(m.Platforms, platform)
}

func validPlatform(p string) bool { return slices.Contains(Platforms, p) }

func relativeInside(p string) bool {
	return p != "" && !filepath.IsAbs(p) && filepath.IsLocal(p)
}

func Parse(name, dir string, data []byte) (*Module, error) {
	m := &Module{Name: name, Dir: dir}
	md, err := toml.Decode(string(data), m)
	if err != nil {
		return nil, fmt.Errorf("module %s: %w", name, err)
	}
	if keys := md.Undecoded(); len(keys) > 0 {
		return nil, fmt.Errorf("module %s: unknown key %q", name, keys[0].String())
	}
	if m.Link == "" {
		m.Link = "dirs"
	}
	if m.Link != "dirs" && m.Link != "files" {
		return nil, fmt.Errorf("module %s: link must be \"dirs\" or \"files\", got %q", name, m.Link)
	}
	for _, p := range m.Platforms {
		if !validPlatform(p) {
			return nil, fmt.Errorf("module %s: unknown platform %q", name, p)
		}
	}
	for _, e := range m.ExtraLinks {
		if !relativeInside(e.Source) || !relativeInside(e.Target) {
			return nil, fmt.Errorf("module %s: extra_link source and target must be relative paths without \"..\"", name)
		}
		if e.Platform != "" && !validPlatform(e.Platform) {
			return nil, fmt.Errorf("module %s: extra_link has unknown platform %q", name, e.Platform)
		}
	}
	return m, nil
}

// Load reads every modules/<name>/module.toml in repo, sorted by name.
func Load(repo string) ([]*Module, error) {
	root := filepath.Join(repo, "modules")
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var mods []*Module
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		data, err := os.ReadFile(filepath.Join(dir, "module.toml"))
		if err != nil {
			return nil, fmt.Errorf("module %s: %w", e.Name(), err)
		}
		m, err := Parse(e.Name(), dir, data)
		if err != nil {
			return nil, err
		}
		mods = append(mods, m)
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Name < mods[j].Name })
	if err := Validate(mods); err != nil {
		return nil, err
	}
	return mods, nil
}

func ByName(mods []*Module) map[string]*Module {
	out := make(map[string]*Module, len(mods))
	for _, m := range mods {
		out[m.Name] = m
	}
	return out
}

// Validate checks that core exists and every requirement exists on all platforms of its dependent.
func Validate(mods []*Module) error {
	byName := ByName(mods)
	if byName[Core] == nil {
		return fmt.Errorf("module %s is missing", Core)
	}
	for _, m := range mods {
		for _, r := range m.Requires {
			req := byName[r]
			if req == nil {
				return fmt.Errorf("module %s requires unknown module %s", m.Name, r)
			}
			for _, p := range Platforms {
				if m.Available(p) && !req.Available(p) {
					return fmt.Errorf("module %s requires %s, which is not available on %s", m.Name, r, p)
				}
			}
		}
	}
	return nil
}

func (m *Module) Steps() ([]string, error) {
	steps, err := filepath.Glob(filepath.Join(m.Dir, "steps", "*.sh"))
	sort.Strings(steps)
	return steps, err
}

func (m *Module) PlatformLabel() string {
	if len(m.Platforms) == 0 {
		return "all"
	}
	return strings.Join(m.Platforms, ",")
}

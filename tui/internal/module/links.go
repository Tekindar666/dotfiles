package module

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Tekindar666/dotfiles/tui/internal/link"
)

// Containers are walked into in "dirs" mode instead of being linked whole.
var containers = map[string]bool{
	".config":      true,
	".local":       true,
	".local/share": true,
	".pi":          true,
	".pi/agent":    true,
}

func skipped(name string) bool { return name == ".DS_Store" }

// Links returns the module's links for platform, from files/, files-<platform>/ and extra_link.
func (m *Module) Links(platform, home string) ([]link.Link, error) {
	var links []link.Link
	add := func(source, rel string) {
		links = append(links, link.Link{Module: m.Name, Source: source, Target: filepath.Join(home, rel)})
	}
	for _, root := range []string{"files", "files-" + platform} {
		dir := filepath.Join(m.Dir, root)
		if fi, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		} else if !fi.IsDir() {
			return nil, fmt.Errorf("module %s: %s is not a directory", m.Name, root)
		}
		var err error
		if m.Link == "files" {
			err = walkFiles(dir, add)
		} else {
			err = walkDirs(dir, "", add)
		}
		if err != nil {
			return nil, fmt.Errorf("module %s: %w", m.Name, err)
		}
	}
	for _, e := range m.ExtraLinks {
		if e.Platform != "" && e.Platform != platform {
			continue
		}
		source := filepath.Join(m.Dir, e.Source)
		if _, err := os.Lstat(source); err != nil {
			return nil, fmt.Errorf("module %s: extra_link source: %w", m.Name, err)
		}
		add(source, e.Target)
	}
	if err := CheckTargets(links); err != nil {
		return nil, err
	}
	return links, nil
}

func walkDirs(root, rel string, add func(source, rel string)) error {
	entries, err := os.ReadDir(filepath.Join(root, rel))
	if err != nil {
		return err
	}
	for _, e := range entries {
		if skipped(e.Name()) {
			continue
		}
		r := filepath.Join(rel, e.Name())
		if e.IsDir() && containers[filepath.ToSlash(r)] {
			if err := walkDirs(root, r, add); err != nil {
				return err
			}
			continue
		}
		add(filepath.Join(root, r), r)
	}
	return nil
}

func walkFiles(root string, add func(source, rel string)) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || skipped(d.Name()) {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		add(path, rel)
		return nil
	})
}

// CheckTargets fails when two links share a target or one target is inside another.
func CheckTargets(links []link.Link) error {
	byTarget := map[string]link.Link{}
	for _, l := range links {
		if o, ok := byTarget[l.Target]; ok {
			return fmt.Errorf("%s and %s both link %s", o.Source, l.Source, l.Target)
		}
		byTarget[l.Target] = l
	}
	for _, l := range links {
		for p := filepath.Dir(l.Target); p != filepath.Dir(p); p = filepath.Dir(p) {
			if o, ok := byTarget[p]; ok {
				return fmt.Errorf("%s (linked to %s) is inside %s (linked to %s)", l.Target, l.Source, o.Target, o.Source)
			}
		}
	}
	return nil
}

// AllLinks returns the links of every module available on platform, keyed by module name.
func AllLinks(mods []*Module, platform, home string) (map[string][]link.Link, error) {
	out := map[string][]link.Link{}
	var all []link.Link
	for _, m := range mods {
		if !m.Available(platform) {
			continue
		}
		links, err := m.Links(platform, home)
		if err != nil {
			return nil, err
		}
		out[m.Name] = links
		all = append(all, links...)
	}
	if err := CheckTargets(all); err != nil {
		return nil, err
	}
	return out, nil
}

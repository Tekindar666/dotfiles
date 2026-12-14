package module

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Tekindar666/dotfiles/tui/internal/link"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func targets(t *testing.T, links []link.Link, home string) []string {
	t.Helper()
	var out []string
	for _, l := range links {
		rel, err := filepath.Rel(home, l.Target)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, rel)
	}
	slices.Sort(out)
	return out
}

func TestParse(t *testing.T) {
	m, err := Parse("lazygit", "/repo/modules/lazygit", []byte(`
description = "Lazygit"
platforms = ["macos"]
requires = ["git"]

[packages]
brew = ["lazygit"]
cask = ["x"]
pacman = ["lazygit"]
aur = ["y"]

[[extra_link]]
source = "files/.config/lazygit/config.yml"
target = "Library/Application Support/lazygit/config.yml"
platform = "macos"
`))
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "lazygit" || m.Description != "Lazygit" || m.Link != "dirs" {
		t.Fatalf("unexpected module: %+v", m)
	}
	if !slices.Equal(m.Requires, []string{"git"}) || !slices.Equal(m.Packages.AUR, []string{"y"}) || !slices.Equal(m.Packages.Cask, []string{"x"}) {
		t.Fatalf("unexpected fields: %+v", m)
	}
	if len(m.ExtraLinks) != 1 || m.ExtraLinks[0].Platform != "macos" {
		t.Fatalf("unexpected extra links: %+v", m.ExtraLinks)
	}
	if !m.Available("macos") || m.Available("arch") {
		t.Fatal("platform filtering is wrong")
	}

	empty, err := Parse("kitty", "/x", nil)
	if err != nil || empty.Link != "dirs" || !empty.Available("arch") || !empty.Available("macos") {
		t.Fatalf("empty module: %+v, %v", empty, err)
	}

	for _, bad := range []string{
		`link = "copy"`,
		`platforms = ["windows"]`,
		`unknown = 1`,
		"[[extra_link]]\nsource = \"../x\"\ntarget = \"y\"",
		"[[extra_link]]\nsource = \"x\"\ntarget = \"/abs\"",
	} {
		if _, err := Parse("bad", "/x", []byte(bad)); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestLoadValidatesRequires(t *testing.T) {
	cases := map[string]map[string]string{
		"unknown module": {"core": "", "a": `requires = ["missing"]`},
		"platform gap":   {"core": "", "a": `requires = ["b"]`, "b": `platforms = ["arch"]`},
		"missing core":   {"a": ""},
	}
	for name, mods := range cases {
		t.Run(name, func(t *testing.T) {
			repo := t.TempDir()
			for n, body := range mods {
				write(t, filepath.Join(repo, "modules", n, "module.toml"), body)
			}
			if _, err := Load(repo); err == nil {
				t.Fatal("expected error")
			}
		})
	}

	repo := t.TempDir()
	write(t, filepath.Join(repo, "modules/core/module.toml"), "")
	write(t, filepath.Join(repo, "modules/mac/module.toml"), `platforms = ["macos"]
requires = ["b"]`)
	write(t, filepath.Join(repo, "modules/b/module.toml"), `platforms = ["macos", "arch"]`)
	mods, err := Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, m := range mods {
		names = append(names, m.Name)
	}
	if !slices.Equal(names, []string{"b", "core", "mac"}) {
		t.Fatalf("names = %v", names)
	}
}

func TestLinksDirsMode(t *testing.T) {
	dir := t.TempDir()
	home := "/home/u"
	for _, f := range []string{
		"files/.zshrc",
		"files/.config/nvim/init.lua",
		"files/.config/starship.toml",
		"files/.local/share/app/x",
		"files/.local/bin/tool",
		"files/.pi/agent/settings.json",
		"files/.pi/agent/skills/a/SKILL.md",
		"files/.pi/web-search.json",
		"files-arch/.config/fcitx5/conf/a.conf",
		"files-macos/.config/mac-only/x",
		"files/.DS_Store",
	} {
		write(t, filepath.Join(dir, f), "x")
	}
	m := &Module{Name: "m", Dir: dir, Link: "dirs"}
	links, err := m.Links("arch", home)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		".config/fcitx5",
		".config/nvim",
		".config/starship.toml",
		".local/bin",
		".local/share/app",
		".pi/agent/settings.json",
		".pi/agent/skills",
		".pi/web-search.json",
		".zshrc",
	}
	if got := targets(t, links, home); !slices.Equal(got, want) {
		t.Fatalf("targets = %v\nwant %v", got, want)
	}
	for _, l := range links {
		if l.Target == "/home/u/.config/nvim" && l.Source != filepath.Join(dir, "files/.config/nvim") {
			t.Fatalf("nvim source = %s", l.Source)
		}
	}
}

func TestLinksFilesModeAndExtraLinks(t *testing.T) {
	dir := t.TempDir()
	home := "/home/u"
	write(t, filepath.Join(dir, "files/.config/git/ignore"), "x")
	write(t, filepath.Join(dir, "files/.gitconfig"), "x")
	write(t, filepath.Join(dir, "files-macos/.config/git/mac"), "x")
	write(t, filepath.Join(dir, "files-arch/.local/share/theme/a.png"), "x")
	m := &Module{Name: "git", Dir: dir, Link: "files", ExtraLinks: []ExtraLink{
		{Source: "files/.gitconfig", Target: "Library/gitconfig", Platform: "macos"},
	}}
	mac, err := m.Links("macos", home)
	if err != nil {
		t.Fatal(err)
	}
	if got := targets(t, mac, home); !slices.Equal(got, []string{".config/git/ignore", ".config/git/mac", ".gitconfig", "Library/gitconfig"}) {
		t.Fatalf("macos targets = %v", got)
	}
	arch, err := m.Links("arch", home)
	if err != nil {
		t.Fatal(err)
	}
	if got := targets(t, arch, home); !slices.Equal(got, []string{".config/git/ignore", ".gitconfig", ".local/share/theme/a.png"}) {
		t.Fatalf("arch targets = %v", got)
	}
}

func TestLinksCollisions(t *testing.T) {
	t.Run("same target in files and files-platform", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "files/.zshrc"), "x")
		write(t, filepath.Join(dir, "files-arch/.zshrc"), "x")
		_, err := (&Module{Name: "zsh", Dir: dir, Link: "dirs"}).Links("arch", "/h")
		if err == nil || !strings.Contains(err.Error(), "files/.zshrc") || !strings.Contains(err.Error(), "files-arch/.zshrc") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("dir link plus file inside it", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "files/.config/app/a"), "x")
		m := &Module{Name: "app", Dir: dir, Link: "dirs", ExtraLinks: []ExtraLink{{Source: "files/.config/app/a", Target: ".config/app/b"}}}
		if _, err := m.Links("arch", "/h"); err == nil || !strings.Contains(err.Error(), "inside") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("across modules", func(t *testing.T) {
		a, b := t.TempDir(), t.TempDir()
		write(t, filepath.Join(a, "files/.config/nvim/init.lua"), "x")
		write(t, filepath.Join(b, "files/.config/nvim/init.lua"), "x")
		mods := []*Module{{Name: "a", Dir: a, Link: "dirs"}, {Name: "b", Dir: b, Link: "files"}}
		if _, err := AllLinks(mods, "arch", "/h"); err == nil {
			t.Fatal("expected collision")
		}
		mods[1].Platforms = []string{"macos"}
		if _, err := AllLinks(mods, "arch", "/h"); err != nil {
			t.Fatalf("unavailable module should be ignored: %v", err)
		}
	})
}

func TestResolve(t *testing.T) {
	mods := []*Module{
		{Name: "core"},
		{Name: "git"},
		{Name: "lazygit", Requires: []string{"git"}},
		{Name: "mac", Platforms: []string{"macos"}},
		{Name: "tmux"},
		{Name: "workmux", Requires: []string{"tmux", "lazygit"}},
	}
	sel, err := Resolve(mods, "arch", []string{"workmux"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(sel.Order, []string{"core", "git", "lazygit", "tmux", "workmux"}) {
		t.Fatalf("order = %v", sel.Order)
	}
	if sel.RequiredBy["tmux"] != "workmux" || sel.RequiredBy["git"] != "lazygit" || sel.RequiredBy["workmux"] != "" {
		t.Fatalf("requiredBy = %v", sel.RequiredBy)
	}
	if sel.RequiredBy["core"] != "" || !sel.Enabled["core"] {
		t.Fatal("core must be enabled without a requirer")
	}

	sel, err = Resolve(mods, "arch", []string{"git", "lazygit"})
	if err != nil || sel.RequiredBy["git"] != "" {
		t.Fatalf("picked required module should not be locked: %v %v", sel.RequiredBy, err)
	}

	if _, err := Resolve(mods, "arch", []string{"mac"}); err == nil {
		t.Fatal("expected unavailable module error")
	}
	if _, err := Resolve(mods, "arch", []string{"nope"}); err == nil {
		t.Fatal("expected unknown module error")
	}
	if got := AvailableNames(mods, "arch"); slices.Contains(got, "mac") || len(got) != 5 {
		t.Fatalf("available = %v", got)
	}
}

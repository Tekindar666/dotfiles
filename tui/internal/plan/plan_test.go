package plan

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Tekindar666/dotfiles/tui/internal/module"
	"github.com/Tekindar666/dotfiles/tui/internal/state"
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

func newEnv(t *testing.T) *Env {
	t.Helper()
	root := t.TempDir()
	repo, home := filepath.Join(root, "repo"), filepath.Join(root, "home")
	write(t, filepath.Join(repo, "modules/core/module.toml"), "")
	write(t, filepath.Join(repo, "modules/core/steps/10-a.sh"), "true")
	write(t, filepath.Join(repo, "modules/nvim/module.toml"), "")
	write(t, filepath.Join(repo, "modules/nvim/files/.config/nvim/init.lua"), "")
	write(t, filepath.Join(repo, "modules/zsh/module.toml"), "")
	write(t, filepath.Join(repo, "modules/zsh/files-arch/.zshrc"), "")
	write(t, filepath.Join(repo, "modules/kitty/module.toml"), "")
	write(t, filepath.Join(repo, "modules/kitty/files/.config/kitty/kitty.conf"), "")
	write(t, filepath.Join(repo, "modules/mac/module.toml"), `platforms = ["macos"]`)
	write(t, filepath.Join(repo, "modules/mac/files/.config/mac/x"), "")
	write(t, filepath.Join(home, ".config/kitty/kitty.conf"), "local")
	mods, err := module.Load(repo)
	if err != nil {
		t.Fatal(err)
	}
	links, err := module.AllLinks(mods, "arch", home)
	if err != nil {
		t.Fatal(err)
	}
	return &Env{Repo: repo, Home: home, Platform: "arch", Modules: mods, Links: links, SkipPackages: true}
}

func TestFirstRunPreselect(t *testing.T) {
	e := newEnv(t)
	if got := e.Preselect(); len(got) != 0 {
		t.Fatalf("empty home preselect = %v", got)
	}
	if err := os.MkdirAll(filepath.Join(e.Home, ".config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(e.Repo, "modules/nvim/files/.config/nvim"), filepath.Join(e.Home, ".config/nvim")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(e.Repo, ".config/zsh/entrypoints/arch.zsh"), filepath.Join(e.Home, ".zshrc")); err != nil {
		t.Fatal(err)
	}
	if got := e.Preselect(); !slices.Equal(got, []string{"nvim", "zsh"}) {
		t.Fatalf("preselect = %v", got)
	}
	got, err := e.InitialPicks()
	if err != nil || !slices.Equal(got, []string{"nvim", "zsh"}) {
		t.Fatalf("initial picks = %v, %v", got, err)
	}
	if err := state.Save(e.Home, []string{"kitty", "mac", "gone"}); err != nil {
		t.Fatal(err)
	}
	got, err = e.InitialPicks()
	if err != nil || !slices.Equal(got, []string{"kitty"}) {
		t.Fatalf("saved picks = %v, %v", got, err)
	}
}

func TestBuildApplyAndUnlink(t *testing.T) {
	e := newEnv(t)
	p, err := e.Build([]string{"nvim", "kitty"})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Join(p.Lines(), "\n")
	for _, want := range []string{"backup " + e.Home + "/.config/kitty", "link " + e.Home + "/.config/nvim", "step core "} {
		if !strings.Contains(lines, want) {
			t.Fatalf("plan missing %q:\n%s", want, lines)
		}
	}
	if strings.Contains(lines, ".zshrc") || strings.Contains(lines, "package") {
		t.Fatalf("unexpected lines:\n%s", lines)
	}
	if err := e.DryRun(p, os.Stderr); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(e.Home, ".config/nvim")); err == nil {
		t.Fatal("dry run changed home")
	}
	if err := e.Apply(p, os.Stderr); err != nil {
		t.Fatal(err)
	}
	saved, found, err := state.Load(e.Home)
	if err != nil || !found || !slices.Equal(saved, []string{"kitty", "nvim"}) {
		t.Fatalf("state = %v %v %v", saved, found, err)
	}
	if e.LinkState("nvim") != "ok" || e.LinkState("zsh") != "missing" {
		t.Fatalf("link states = %s %s", e.LinkState("nvim"), e.LinkState("zsh"))
	}

	p, err = e.Build([]string{"kitty"})
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, a := range p.Actions {
		actions = append(actions, a.String())
	}
	if !slices.Equal(actions, []string{"unlink " + e.Home + "/.config/nvim"}) {
		t.Fatalf("actions = %v", actions)
	}
	if _, err := e.Build([]string{"mac"}); err == nil {
		t.Fatal("expected unavailable module error")
	}
}

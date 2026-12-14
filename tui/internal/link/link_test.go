package link

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

type fixture struct {
	t    *testing.T
	home string
	repo string
}

func newFixture(t *testing.T) fixture {
	root := t.TempDir()
	f := fixture{t: t, home: filepath.Join(root, "home"), repo: filepath.Join(root, "repo")}
	f.file(f.home, ".keep")
	return f
}

func (f fixture) file(base, rel string) string {
	f.t.Helper()
	p := filepath.Join(base, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func (f fixture) symlink(dest, rel string) string {
	f.t.Helper()
	p := filepath.Join(f.home, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Symlink(dest, p); err != nil {
		f.t.Fatal(err)
	}
	return p
}

func (f fixture) link(module, source, target string) Link {
	return Link{Module: module, Source: filepath.Join(f.repo, source), Target: filepath.Join(f.home, target)}
}

func (f fixture) lines(actions []Action) []string {
	var out []string
	for _, a := range actions {
		s := strings.ReplaceAll(a.String(), f.home+"/", "~/")
		out = append(out, strings.ReplaceAll(s, f.repo+"/", "@/"))
	}
	return out
}

func (f fixture) apply(actions []Action) {
	f.t.Helper()
	for _, a := range actions {
		if err := Apply(a); err != nil {
			f.t.Fatal(err)
		}
	}
}

func expect(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

func TestPlanStates(t *testing.T) {
	f := newFixture(t)
	f.file(f.repo, "modules/nvim/files/.config/nvim/init.lua")
	f.file(f.repo, "modules/zsh/files-arch/.zshrc")
	f.file(f.repo, "modules/git/files/.gitconfig")
	f.file(f.repo, "modules/kitty/files/.config/kitty/kitty.conf")
	f.file(f.repo, "modules/zed/files/.config/zed/settings.json")
	f.file(f.home, ".config/kitty/local.conf")
	f.symlink(filepath.Join(f.repo, "modules/nvim/files/.config/nvim"), ".config/nvim")
	f.symlink(filepath.Join(f.repo, ".config/zsh/entrypoints/arch.zsh"), ".zshrc")
	f.symlink("/elsewhere/gitconfig", ".gitconfig")

	enabled := []Link{
		f.link("nvim", "modules/nvim/files/.config/nvim", ".config/nvim"),
		f.link("zsh", "modules/zsh/files-arch/.zshrc", ".zshrc"),
		f.link("git", "modules/git/files/.gitconfig", ".gitconfig"),
		f.link("kitty", "modules/kitty/files/.config/kitty", ".config/kitty"),
		f.link("zed", "modules/zed/files/.config/zed", ".config/zed"),
	}
	states := map[string]State{}
	for _, l := range enabled {
		states[l.Module] = Inspect(f.home, f.repo, l.Target, l.Source).State
	}
	want := map[string]State{"nvim": OK, "zsh": Old, "git": Conflict, "kitty": Conflict, "zed": Missing}
	for k, v := range want {
		if states[k] != v {
			t.Errorf("%s state = %s, want %s", k, states[k], v)
		}
	}

	actions := Plan(f.home, f.repo, enabled, nil, now)
	expect(t, f.lines(actions), []string{
		"repoint ~/.zshrc -> @/modules/zsh/files-arch/.zshrc",
		"backup ~/.gitconfig -> ~/.gitconfig.backup.20260102_030405",
		"link ~/.gitconfig -> @/modules/git/files/.gitconfig",
		"backup ~/.config/kitty -> ~/.config/kitty.backup.20260102_030405",
		"link ~/.config/kitty -> @/modules/kitty/files/.config/kitty",
		"link ~/.config/zed -> @/modules/zed/files/.config/zed",
	})
	f.apply(actions)
	if _, err := os.Stat(filepath.Join(f.home, ".config/kitty.backup.20260102_030405/local.conf")); err != nil {
		t.Fatal("backup lost local file")
	}
	if dest, _ := os.Readlink(filepath.Join(f.home, ".gitconfig.backup.20260102_030405")); dest != "/elsewhere/gitconfig" {
		t.Fatalf("backup link = %q", dest)
	}
	if again := Plan(f.home, f.repo, enabled, nil, now); len(again) != 0 {
		t.Fatalf("second plan not empty: %v", f.lines(again))
	}
}

func TestPlanRelativeAndResolvedRepoLinks(t *testing.T) {
	f := newFixture(t)
	f.file(f.repo, "modules/zsh/files-arch/.zshrc")
	f.symlink("../repo/.config/zsh/entrypoints/arch.zsh", ".zshrc")
	alias := filepath.Join(filepath.Dir(f.repo), "alias")
	if err := os.Symlink(f.repo, alias); err != nil {
		t.Fatal(err)
	}
	f.symlink(filepath.Join(alias, "old/starship.toml"), ".config/starship.toml")
	enabled := []Link{
		f.link("zsh", "modules/zsh/files-arch/.zshrc", ".zshrc"),
		f.link("starship", "modules/starship/files/.config/starship.toml", ".config/starship.toml"),
	}
	expect(t, f.lines(Plan(f.home, f.repo, enabled, nil, now)), []string{
		"repoint ~/.zshrc -> @/modules/zsh/files-arch/.zshrc",
		"repoint ~/.config/starship.toml -> @/modules/starship/files/.config/starship.toml",
	})
}

func TestPlanAncestorLinkReplacement(t *testing.T) {
	f := newFixture(t)
	f.file(f.repo, ".local/share/fcitx5/themes/nordic/theme.conf")
	f.file(f.repo, "modules/fcitx5/files-arch/.local/share/fcitx5/themes/nordic/theme.conf")
	f.file(f.repo, "modules/fcitx5/files-arch/.local/share/fcitx5/themes/nordic/arrow.png")
	f.symlink(filepath.Join(f.repo, ".local/share/fcitx5/themes/nordic"), ".local/share/fcitx5/themes/nordic")
	base := "modules/fcitx5/files-arch/.local/share/fcitx5/themes/nordic/"
	enabled := []Link{
		f.link("fcitx5", base+"arrow.png", ".local/share/fcitx5/themes/nordic/arrow.png"),
		f.link("fcitx5", base+"theme.conf", ".local/share/fcitx5/themes/nordic/theme.conf"),
	}
	if st := Inspect(f.home, f.repo, enabled[0].Target, enabled[0].Source); st.State != Old || !strings.HasSuffix(st.Ancestor, "themes/nordic") {
		t.Fatalf("status = %+v", st)
	}
	actions := Plan(f.home, f.repo, enabled, nil, now)
	expect(t, f.lines(actions), []string{
		"replace-dir ~/.local/share/fcitx5/themes/nordic",
		"link ~/.local/share/fcitx5/themes/nordic/arrow.png -> @/" + base + "arrow.png",
		"link ~/.local/share/fcitx5/themes/nordic/theme.conf -> @/" + base + "theme.conf",
	})
	f.apply(actions)
	fi, err := os.Lstat(filepath.Join(f.home, ".local/share/fcitx5/themes/nordic"))
	if err != nil || !fi.IsDir() {
		t.Fatal("nordic should be a real directory")
	}
	if _, err := os.Stat(filepath.Join(f.repo, ".local/share/fcitx5/themes/nordic/theme.conf")); err != nil {
		t.Fatal("repo file must not be touched")
	}
	if again := Plan(f.home, f.repo, enabled, nil, now); len(again) != 0 {
		t.Fatalf("second plan not empty: %v", f.lines(again))
	}
}

func TestPlanUnlinksDisabledModules(t *testing.T) {
	f := newFixture(t)
	f.symlink(filepath.Join(f.repo, "modules/kitty/files/.config/kitty"), ".config/kitty")
	f.symlink(filepath.Join(f.repo, ".config/zed"), ".config/zed")
	f.symlink("/elsewhere/lsd", ".config/lsd")
	f.file(f.home, ".config/zsh/local.zsh")
	f.symlink(filepath.Join(f.repo, ".local/share/fcitx5/themes/nordic"), ".local/share/fcitx5/themes/nordic")
	disabled := []Link{
		f.link("kitty", "modules/kitty/files/.config/kitty", ".config/kitty"),
		f.link("zed", "modules/zed/files/.config/zed", ".config/zed"),
		f.link("lsd", "modules/lsd/files/.config/lsd", ".config/lsd"),
		f.link("zsh", "modules/zsh/files/.config/zsh", ".config/zsh"),
		f.link("missing", "modules/missing/files/x", "x"),
		f.link("fcitx5", "modules/fcitx5/files-arch/a", ".local/share/fcitx5/themes/nordic/a"),
		f.link("fcitx5", "modules/fcitx5/files-arch/b", ".local/share/fcitx5/themes/nordic/b"),
	}
	actions := Plan(f.home, f.repo, nil, disabled, now)
	expect(t, f.lines(actions), []string{
		"unlink ~/.config/kitty",
		"unlink ~/.config/zed",
		"unlink ~/.local/share/fcitx5/themes/nordic",
	})
	f.apply(actions)
	if _, err := os.Lstat(filepath.Join(f.home, ".config/lsd")); err != nil {
		t.Fatal("outside link must stay")
	}
	if _, err := os.Stat(filepath.Join(f.home, ".config/zsh/local.zsh")); err != nil {
		t.Fatal("real files must stay")
	}
}

func TestApplyRefusesToRemoveRealFiles(t *testing.T) {
	f := newFixture(t)
	p := f.file(f.home, "real")
	for _, kind := range []Kind{KindUnlink, KindRepoint, KindReplaceDir} {
		if err := Apply(Action{Kind: kind, Path: p, Source: "/x"}); err == nil {
			t.Fatalf("%s removed a real file", kind)
		}
	}
}

func TestBackupNameIsUnique(t *testing.T) {
	f := newFixture(t)
	target := f.file(f.home, "conf")
	f.file(f.home, "conf.backup.20260102_030405")
	if got := backupPath(target, now); got != target+".backup.20260102_030405.1" {
		t.Fatalf("backup = %s", got)
	}
}

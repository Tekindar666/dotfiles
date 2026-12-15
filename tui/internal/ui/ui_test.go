package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/Tekindar666/dotfiles/tui/internal/plan"
	"github.com/Tekindar666/dotfiles/tui/internal/skill"
)

func TestWrapRowsKeepsLongCommandsVisible(t *testing.T) {
	long := "package sudo pacman -Syu --needed " + strings.TrimSpace(strings.Repeat("some-package ", 12))
	rows := wrapRows([]string{long, "step core /x.sh"}, 30)
	if len(rows) < 3 {
		t.Fatalf("expected wrapping, got %d rows", len(rows))
	}
	var plain []string
	for _, r := range rows {
		s := ansi.Strip(r)
		if ansi.StringWidth(s) > 30 {
			t.Fatalf("row wider than 30: %q", s)
		}
		plain = append(plain, s)
	}
	if got := strings.Join(plain[:len(plain)-1], " "); got != long {
		t.Fatalf("wrapped text changed:\n%s", got)
	}
	if plain[len(plain)-1] != "step core /x.sh" {
		t.Fatalf("last row = %q", plain[len(plain)-1])
	}
}

func TestWrapTextHardWrapsLongWords(t *testing.T) {
	got := wrapText("link /a/very/long/path/that/does/not/fit", 10)
	if !slices.Equal(got, []string{"link", "/a/very/lo", "ng/path/th", "at/does/no", "t/fit"}) {
		t.Fatalf("got %q", got)
	}
}

func TestScrollCoversWrappedRows(t *testing.T) {
	m := &model{lines: []string{strings.Repeat("a ", 50)}, width: 10, height: 24, screen: planScreen}
	for range 100 {
		m.updatePlan("down")
	}
	if want := len(m.rows()) - 1; want < 5 || m.scroll != want {
		t.Fatalf("scroll = %d, want %d", m.scroll, want)
	}
}

func skillRepo(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		path := filepath.Join(skill.Root(dir), n, "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("---\nname: "+n+"\ndescription: Skill "+n+".\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init"}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func TestSkillsScreenRemovesMarked(t *testing.T) {
	dir := skillRepo(t, "a", "b", "c")
	m := &model{env: &plan.Env{Repo: dir}, width: 80, height: 24}
	m.updateModules("s")
	if m.screen != skillsScreen || len(m.skills) != 3 {
		t.Fatalf("screen = %v, skills = %d", m.screen, len(m.skills))
	}
	if m.updateSkills("enter"); m.screen != skillsScreen {
		t.Fatal("enter with nothing marked should not ask")
	}
	for _, key := range []string{"j", "d", "j", "d", "d", "enter"} {
		m.updateSkills(key)
	}
	if m.screen != skillsConfirmScreen || !strings.Contains(ansi.Strip(m.View().Content), "remove 1 skill? (y/n)") {
		t.Fatalf("expected confirm for 1 skill, screen = %v", m.screen)
	}
	m.updateSkills("y")
	if m.screen != skillsScreen || m.skillFailed || m.skillMsg != "removed b (uncommitted)" {
		t.Fatalf("msg = %q", m.skillMsg)
	}
	var left []string
	for _, s := range m.skills {
		left = append(left, s.Dir)
	}
	if !slices.Equal(left, []string{"a", "c"}) || len(m.marked) != 0 {
		t.Fatalf("left = %v, marked = %v", left, m.marked)
	}
	if m.updateSkills("esc"); m.screen != modulesScreen {
		t.Fatal("esc should go back to modules")
	}
}

func TestSkillsScreenShowsRefusal(t *testing.T) {
	dir := skillRepo(t, "a")
	if err := os.WriteFile(filepath.Join(skill.Root(dir), "a", "new.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &model{env: &plan.Env{Repo: dir}, width: 80, height: 24}
	m.updateModules("s")
	for _, key := range []string{"d", "enter", "y"} {
		m.updateSkills(key)
	}
	if !m.skillFailed || !strings.Contains(m.skillMsg, "untracked") || len(m.skills) != 1 || !m.marked["a"] {
		t.Fatalf("msg = %q, skills = %d, marked = %v", m.skillMsg, len(m.skills), m.marked)
	}
}

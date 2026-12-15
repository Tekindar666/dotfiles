package skill

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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

func git(t *testing.T, repo string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// repo creates a committed git repo with skills a, b (named "bee") and c.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	root := Root(dir)
	write(t, filepath.Join(root, "a/SKILL.md"), "---\nname: a\ndescription: Does a.\n---\n\n# A\n")
	write(t, filepath.Join(root, "b/SKILL.md"), "---\nname: bee\ndescription: \"Does b: quoted.\"\n---\n")
	write(t, filepath.Join(root, "b/notes.md"), "x")
	write(t, filepath.Join(root, "c/SKILL.md"), "# no frontmatter\n")
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init")
	return dir
}

func dirs(skills []Skill) []string {
	var out []string
	for _, s := range skills {
		out = append(out, s.Dir)
	}
	return out
}

func TestList(t *testing.T) {
	dir := repo(t)
	write(t, filepath.Join(Root(dir), "empty/README.md"), "not a skill")
	skills, err := List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := dirs(skills); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("dirs = %v", got)
	}
	want := []Skill{
		{Dir: "a", Name: "a", Description: "Does a."},
		{Dir: "b", Name: "bee", Description: "Does b: quoted."},
		{Dir: "c", Name: "c"},
	}
	for i, s := range skills {
		s.Path = ""
		if s != want[i] {
			t.Errorf("skill %d = %+v, want %+v", i, s, want[i])
		}
	}
	if skills[1].Label() != "bee (b/)" || skills[0].Label() != "a" {
		t.Fatalf("labels = %q %q", skills[0].Label(), skills[1].Label())
	}

	if skills, err := List(t.TempDir()); err != nil || len(skills) != 0 {
		t.Fatalf("empty repo: %v %v", skills, err)
	}
}

func TestFrontmatter(t *testing.T) {
	got := frontmatter([]byte("---\r\nname: x\r\ndescription: >\r\n  Long text\r\n  over lines.\r\nother: 'y'\r\n---\r\nname: body\r\n"))
	if got["name"] != "x" || got["description"] != "Long text over lines." || got["other"] != "y" {
		t.Fatalf("got %q", got)
	}
	if got := frontmatter([]byte("name: x\n")); len(got) != 0 {
		t.Fatalf("no frontmatter: %q", got)
	}
}

func TestRemoveCleanTrackedSkill(t *testing.T) {
	dir := repo(t)
	removed, err := Remove(dir, []string{"a", "bee", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if got := dirs(removed); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("removed = %v", got)
	}
	skills, _ := List(dir)
	if got := dirs(skills); !slices.Equal(got, []string{"c"}) {
		t.Fatalf("left = %v", got)
	}
}

func TestRemoveRefuses(t *testing.T) {
	cases := map[string]struct {
		setup func(t *testing.T, dir string)
		want  string
	}{
		"unknown name": {func(*testing.T, string) {}, "unknown skill"},
		"modified file": {func(t *testing.T, dir string) {
			write(t, filepath.Join(Root(dir), "b/notes.md"), "changed")
		}, "uncommitted"},
		"untracked file": {func(t *testing.T, dir string) {
			write(t, filepath.Join(Root(dir), "b/new.md"), "new")
		}, "untracked"},
		"not a git repo": {func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
				t.Fatal(err)
			}
		}, "git status failed"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			tc.setup(t, dir)
			target := "b"
			if name == "unknown name" {
				target = "nope"
			}
			removed, err := Remove(dir, []string{"a", target})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if len(removed) != 0 {
				t.Fatalf("removed = %v", dirs(removed))
			}
			skills, _ := List(dir)
			if got := dirs(skills); !slices.Equal(got, []string{"a", "b", "c"}) {
				t.Fatalf("nothing should be removed, left = %v", got)
			}
		})
	}
}

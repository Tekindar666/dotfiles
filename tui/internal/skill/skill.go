package skill

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Skill struct {
	Dir         string
	Path        string
	Name        string
	Description string
}

// Label is the skill name, plus the folder name when they differ.
func (s Skill) Label() string {
	if s.Name == s.Dir {
		return s.Name
	}
	return s.Name + " (" + s.Dir + "/)"
}

func Root(repo string) string {
	return filepath.Join(repo, "modules", "pi", "files", ".pi", "agent", "skills")
}

// List reads every <root>/<dir>/SKILL.md, sorted by folder name.
func List(repo string) ([]Skill, error) {
	root := Root(repo)
	files, err := filepath.Glob(filepath.Join(root, "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	var skills []Skill
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		dir := filepath.Dir(f)
		s := Skill{Dir: filepath.Base(dir), Path: dir}
		fields := frontmatter(data)
		s.Name, s.Description = fields["name"], fields["description"]
		if s.Name == "" {
			s.Name = s.Dir
		}
		skills = append(skills, s)
	}
	return skills, nil
}

// frontmatter reads top-level "key: value" lines between the leading "---" lines.
// Indented lines continue the previous value, which covers folded and block scalars.
func frontmatter(data []byte) map[string]string {
	fields := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != "---" {
		return fields
	}
	key := ""
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		if key != "" && strings.TrimSpace(line) != "" && (line[0] == ' ' || line[0] == '\t') {
			fields[key] = strings.TrimSpace(fields[key] + " " + strings.TrimSpace(line))
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) != k {
			key = ""
			continue
		}
		key = k
		fields[key] = unquote(strings.TrimSpace(v))
	}
	return fields
}

func unquote(v string) string {
	switch {
	case strings.HasPrefix(v, ">") || strings.HasPrefix(v, "|"):
		return ""
	case len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0]:
		return v[1 : len(v)-1]
	}
	return v
}

// Find matches a folder name first, then a frontmatter name.
func Find(skills []Skill, name string) (Skill, bool) {
	for _, s := range skills {
		if s.Dir == name {
			return s, true
		}
	}
	for _, s := range skills {
		if s.Name == name {
			return s, true
		}
	}
	return Skill{}, false
}

// Check resolves names to skills and refuses any that is unknown or has
// uncommitted or untracked files, since deleting those would lose work git can't restore.
func Check(repo string, names []string) ([]Skill, error) {
	all, err := List(repo)
	if err != nil {
		return nil, err
	}
	root := Root(repo)
	var out []Skill
	seen := map[string]bool{}
	for _, name := range names {
		s, ok := Find(all, name)
		if !ok {
			return nil, fmt.Errorf("unknown skill %q", name)
		}
		if seen[s.Dir] {
			continue
		}
		seen[s.Dir] = true
		if filepath.Dir(s.Path) != root || s.Dir == "." || s.Dir == ".." {
			return nil, fmt.Errorf("skill %s: %s is not directly inside %s", name, s.Path, root)
		}
		if err := clean(repo, s.Path); err != nil {
			return nil, fmt.Errorf("skill %s: %w", name, err)
		}
		out = append(out, s)
	}
	return out, nil
}

func clean(repo, dir string) error {
	cmd := exec.Command("git", "-C", repo, "status", "--porcelain", "--", dir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("git status failed: %s", msg)
		}
		return fmt.Errorf("git status failed: %w", err)
	}
	if changes := strings.TrimSpace(string(out)); changes != "" {
		return errors.New("has uncommitted or untracked files:\n" + changes)
	}
	return nil
}

// Remove checks every name, then deletes the skill folders from the checkout.
// It runs no git commands that change the repo; the removal is left uncommitted.
func Remove(repo string, names []string) ([]Skill, error) {
	skills, err := Check(repo, names)
	if err != nil {
		return nil, err
	}
	for i, s := range skills {
		if err := os.RemoveAll(s.Path); err != nil {
			return skills[:i], fmt.Errorf("removing %s: %w", s.Dir, err)
		}
	}
	return skills, nil
}

package link

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Link struct {
	Module string
	Source string
	Target string
}

type State string

const (
	OK       State = "ok"
	Missing  State = "missing"
	Old      State = "old"
	Conflict State = "conflict"
)

type Status struct {
	State State
	// Ancestor is the highest parent of the target that is a link into the repo.
	Ancestor string
}

type Kind string

const (
	KindLink       Kind = "link"
	KindRepoint    Kind = "repoint"
	KindBackup     Kind = "backup"
	KindUnlink     Kind = "unlink"
	KindReplaceDir Kind = "replace-dir"
)

type Action struct {
	Kind   Kind
	Module string
	Path   string
	Source string
	Backup string
}

func (a Action) String() string {
	switch a.Kind {
	case KindLink, KindRepoint:
		return fmt.Sprintf("%s %s -> %s", a.Kind, a.Path, a.Source)
	case KindBackup:
		return fmt.Sprintf("%s %s -> %s", a.Kind, a.Path, a.Backup)
	default:
		return fmt.Sprintf("%s %s", a.Kind, a.Path)
	}
}

func within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

// resolve evaluates symlinks in the longest existing prefix of path.
func resolve(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(resolve(parent), filepath.Base(path))
}

func isSymlink(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode()&fs.ModeSymlink != 0
}

func destination(path string) (string, bool) {
	dest, err := os.Readlink(path)
	if err != nil {
		return "", false
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(path), dest)
	}
	return filepath.Clean(dest), true
}

// IntoRepo reports whether path is a symlink whose destination lies under repo.
func IntoRepo(path, repo string) bool {
	dest, ok := destination(path)
	if !ok {
		return false
	}
	return within(dest, repo) || within(resolve(dest), resolve(repo))
}

func repoAncestor(home, repo, target string) string {
	found := ""
	for p := filepath.Dir(target); within(p, home) && p != home; p = filepath.Dir(p) {
		if isSymlink(p) && IntoRepo(p, repo) {
			found = p
		}
	}
	return found
}

func Inspect(home, repo, target, source string) Status {
	if a := repoAncestor(home, repo, target); a != "" {
		return Status{State: Old, Ancestor: a}
	}
	fi, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return Status{State: Missing}
	}
	if err != nil || fi.Mode()&fs.ModeSymlink == 0 {
		return Status{State: Conflict}
	}
	if dest, _ := destination(target); dest == filepath.Clean(source) {
		return Status{State: OK}
	}
	if IntoRepo(target, repo) {
		return Status{State: Old}
	}
	return Status{State: Conflict}
}

func backupPath(target string, now time.Time) string {
	base := target + ".backup." + now.Format("20060102_150405")
	path := base
	for i := 1; ; i++ {
		if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
			return path
		}
		path = fmt.Sprintf("%s.%d", base, i)
	}
}

// Plan lists the actions that link enabled targets and remove repo links of disabled ones.
func Plan(home, repo string, enabled, disabled []Link, now time.Time) []Action {
	var actions []Action
	replaced := map[string]bool{}
	for _, l := range enabled {
		st := Inspect(home, repo, l.Target, l.Source)
		add := func(kind Kind) {
			actions = append(actions, Action{Kind: kind, Module: l.Module, Path: l.Target, Source: l.Source})
		}
		switch {
		case st.Ancestor != "":
			if !replaced[st.Ancestor] {
				replaced[st.Ancestor] = true
				actions = append(actions, Action{Kind: KindReplaceDir, Module: l.Module, Path: st.Ancestor})
			}
			add(KindLink)
		case st.State == Missing:
			add(KindLink)
		case st.State == Old:
			add(KindRepoint)
		case st.State == Conflict:
			actions = append(actions, Action{Kind: KindBackup, Module: l.Module, Path: l.Target, Backup: backupPath(l.Target, now)})
			add(KindLink)
		}
	}
	for _, l := range disabled {
		if a := repoAncestor(home, repo, l.Target); a != "" {
			if !replaced[a] {
				replaced[a] = true
				actions = append(actions, Action{Kind: KindUnlink, Module: l.Module, Path: a})
			}
			continue
		}
		if isSymlink(l.Target) && IntoRepo(l.Target, repo) {
			actions = append(actions, Action{Kind: KindUnlink, Module: l.Module, Path: l.Target})
		}
	}
	return actions
}

func Apply(a Action) error {
	switch a.Kind {
	case KindLink:
		if err := os.MkdirAll(filepath.Dir(a.Path), 0o755); err != nil {
			return err
		}
		return os.Symlink(a.Source, a.Path)
	case KindRepoint:
		if err := removeLink(a.Path); err != nil {
			return err
		}
		return os.Symlink(a.Source, a.Path)
	case KindBackup:
		return os.Rename(a.Path, a.Backup)
	case KindUnlink:
		return removeLink(a.Path)
	case KindReplaceDir:
		if err := removeLink(a.Path); err != nil {
			return err
		}
		return os.Mkdir(a.Path, 0o755)
	}
	return fmt.Errorf("unknown action %q", a.Kind)
}

func removeLink(path string) error {
	if !isSymlink(path) {
		return fmt.Errorf("refusing to remove %s: not a symlink", path)
	}
	return os.Remove(path)
}

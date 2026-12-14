package pkg

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"runtime"
	"slices"
	"strings"

	"github.com/Tekindar666/dotfiles/tui/internal/module"
)

const (
	homebrewInstall = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`
	yayBootstrap    = `tmp="$(mktemp -d)" && trap 'rm -rf "$tmp"' EXIT && git clone https://aur.archlinux.org/yay-bin.git "$tmp/yay-bin" && cd "$tmp/yay-bin" && makepkg -si`
)

// Host describes the package tools found on this machine.
type Host struct {
	Root bool
	Brew string
	Yay  bool
}

func DetectHost() Host {
	h := Host{Root: os.Geteuid() == 0}
	if p, err := exec.LookPath("brew"); err == nil {
		h.Brew = p
	} else {
		for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
			if _, err := os.Stat(p); err == nil {
				h.Brew = p
				break
			}
		}
	}
	_, err := exec.LookPath("yay")
	h.Yay = err == nil
	return h
}

// Status holds installed package names per manager; a nil set means unknown.
type Status struct {
	Brew   map[string]bool
	Cask   map[string]bool
	Pacman map[string]bool
}

func list(name string, args ...string) map[string]bool {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return nil
	}
	set := map[string]bool{}
	for _, line := range strings.Fields(string(out)) {
		set[line] = true
	}
	return set
}

func Query(platform string, host Host) Status {
	var s Status
	switch platform {
	case "macos":
		if host.Brew != "" {
			s.Brew = list(host.Brew, "list", "--formula", "-1")
			s.Cask = list(host.Brew, "list", "--cask", "-1")
		}
	case "arch":
		if p, err := exec.LookPath("pacman"); err == nil {
			s.Pacman = list(p, "-Qq")
		}
	}
	return s
}

// installed reports whether a package is in set; brew lists tap formulae by short name.
func installed(set map[string]bool, name string) bool {
	return set != nil && set[path.Base(name)]
}

type group struct {
	names []string
	set   map[string]bool
}

func groups(platform string, p module.Packages, s Status) []group {
	if platform == "macos" {
		return []group{{p.Brew, s.Brew}, {p.Cask, s.Cask}}
	}
	return []group{{p.Pacman, s.Pacman}, {p.AUR, s.Pacman}}
}

// Count returns installed and total packages of m; known is false when a manager is missing.
func (s Status) Count(m *module.Module, platform string) (have, total int, known bool) {
	known = true
	for _, g := range groups(platform, m.Packages, s) {
		if len(g.names) > 0 && g.set == nil {
			known = false
		}
		for _, n := range g.names {
			total++
			if installed(g.set, n) {
				have++
			}
		}
	}
	return have, total, known
}

func collect(mods []*module.Module, pick func(module.Packages) []string) []string {
	var out []string
	for _, m := range mods {
		for _, n := range pick(m.Packages) {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

func missing(names []string, set map[string]bool) []string {
	var out []string
	for _, n := range names {
		if !installed(set, n) {
			out = append(out, n)
		}
	}
	return out
}

// Commands returns the shell commands that install packages of mods.
func Commands(platform string, mods []*module.Module, s Status, host Host) ([]string, error) {
	var cmds []string
	switch platform {
	case "macos":
		formulae := missing(collect(mods, func(p module.Packages) []string { return p.Brew }), s.Brew)
		casks := missing(collect(mods, func(p module.Packages) []string { return p.Cask }), s.Cask)
		if len(formulae) == 0 && len(casks) == 0 {
			return nil, nil
		}
		brew := host.Brew
		if brew == "" {
			cmds = append(cmds, homebrewInstall)
			brew = "/usr/local/bin/brew"
			if runtime.GOARCH == "arm64" {
				brew = "/opt/homebrew/bin/brew"
			}
		}
		if len(formulae) > 0 {
			cmds = append(cmds, fmt.Sprintf("%s install %s", brew, strings.Join(formulae, " ")))
		}
		if len(casks) > 0 {
			cmds = append(cmds, fmt.Sprintf("%s install --cask %s", brew, strings.Join(casks, " ")))
		}
	case "arch":
		if pac := collect(mods, func(p module.Packages) []string { return p.Pacman }); len(pac) > 0 {
			sudo := "sudo "
			if host.Root {
				sudo = ""
			}
			cmds = append(cmds, fmt.Sprintf("%spacman -Syu --needed %s", sudo, strings.Join(pac, " ")))
		}
		if aur := missing(collect(mods, func(p module.Packages) []string { return p.AUR }), s.Pacman); len(aur) > 0 {
			if host.Root {
				return nil, errors.New("refusing to install AUR packages as root; run as your normal user")
			}
			if !host.Yay {
				cmds = append(cmds, yayBootstrap)
			}
			cmds = append(cmds, "yay -S --needed "+strings.Join(aur, " "))
		}
	}
	return cmds, nil
}

func Run(command string) error {
	cmd := exec.Command("bash", "-c", command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

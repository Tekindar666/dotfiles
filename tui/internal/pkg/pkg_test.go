package pkg

import (
	"slices"
	"strings"
	"testing"

	"github.com/Tekindar666/dotfiles/tui/internal/module"
)

var mods = []*module.Module{
	{Name: "core", Packages: module.Packages{Brew: []string{"bat", "fd"}, Cask: []string{"font"}, Pacman: []string{"bat", "fd"}}},
	{Name: "workmux", Packages: module.Packages{Brew: []string{"raine/workmux/workmux"}, AUR: []string{"workmux-bin"}}},
}

func TestCommandsMacOS(t *testing.T) {
	s := Status{Brew: map[string]bool{"bat": true, "workmux": true}, Cask: map[string]bool{"font": true}}
	got, err := Commands("macos", mods, s, Host{Brew: "brew"})
	if err != nil || !slices.Equal(got, []string{"brew install fd"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	got, _ = Commands("macos", mods, Status{}, Host{})
	if len(got) != 3 || got[0] != homebrewInstall || !strings.HasSuffix(got[1], "/bin/brew install bat fd raine/workmux/workmux") ||
		!strings.HasSuffix(got[2], "/bin/brew install --cask font") {
		t.Fatalf("got %v", got)
	}
	if have, total, known := s.Count(mods[0], "macos"); have != 2 || total != 3 || !known {
		t.Fatalf("count = %d/%d %v", have, total, known)
	}
	if _, _, known := (Status{}).Count(mods[0], "macos"); known {
		t.Fatal("missing brew should be unknown")
	}
}

func TestCommandsArch(t *testing.T) {
	s := Status{Pacman: map[string]bool{"bat": true}}
	got, err := Commands("arch", mods, s, Host{})
	if err != nil || !slices.Equal(got, []string{"sudo pacman -Syu --needed bat fd", yayBootstrap, "yay -S --needed workmux-bin"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	got, _ = Commands("arch", mods[:1], s, Host{Root: true})
	if !slices.Equal(got, []string{"pacman -Syu --needed bat fd"}) {
		t.Fatalf("root got %v", got)
	}
	if _, err := Commands("arch", mods, s, Host{Root: true}); err == nil {
		t.Fatal("AUR as root must fail")
	}
	s.Pacman["workmux-bin"] = true
	got, _ = Commands("arch", mods, s, Host{})
	if len(got) != 1 {
		t.Fatalf("installed AUR package should be skipped: %v", got)
	}
}

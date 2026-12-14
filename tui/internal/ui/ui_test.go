package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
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

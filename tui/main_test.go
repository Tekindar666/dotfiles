package main

import (
	"slices"
	"testing"
)

func TestParseSkills(t *testing.T) {
	o, err := parse([]string{"--repo", "/r", "skills", "rm", "a", "--yes", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if o.command != "skills" || !o.yes || o.repo != "/r" || !slices.Equal(o.args, []string{"rm", "a", "b"}) {
		t.Fatalf("options = %+v", o)
	}
	if o, err := parse([]string{"skills"}); err != nil || len(o.args) != 0 {
		t.Fatalf("list: %+v %v", o, err)
	}
	for _, bad := range [][]string{
		{"skills", "rm"},
		{"skills", "ls"},
		{"skills", "--yes"},
		{"skills", "rm", "a", "--dry-run"},
		{"skills", "--modules", "all"},
		{"plan", "extra"},
		{"plan", "--yes"},
	} {
		if _, err := parse(bad); err == nil {
			t.Errorf("expected error for %v", bad)
		}
	}
}

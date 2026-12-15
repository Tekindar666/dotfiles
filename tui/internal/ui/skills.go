package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Tekindar666/dotfiles/tui/internal/skill"
)

func (m *model) loadSkills() {
	m.skills, m.skillErr = skill.List(m.env.Repo)
	present := map[string]bool{}
	for _, s := range m.skills {
		present[s.Dir] = true
	}
	for dir := range m.marked {
		if !present[dir] {
			delete(m.marked, dir)
		}
	}
	m.skillCursor = max(min(m.skillCursor, len(m.skills)-1), 0)
}

func (m *model) markedDirs() []string {
	var dirs []string
	for _, s := range m.skills {
		if m.marked[s.Dir] {
			dirs = append(dirs, s.Dir)
		}
	}
	return dirs
}

func (m *model) updateSkills(key string) (tea.Model, tea.Cmd) {
	if m.screen == skillsConfirmScreen {
		switch key {
		case "y":
			m.removeMarked()
			m.screen = skillsScreen
		case "n", "esc":
			m.screen = skillsScreen
		}
		return m, nil
	}
	switch key {
	case "q":
		return m, tea.Quit
	case "esc":
		m.screen = modulesScreen
	case "up", "k":
		if m.skillCursor > 0 {
			m.skillCursor--
		}
	case "down", "j":
		if m.skillCursor < len(m.skills)-1 {
			m.skillCursor++
		}
	case "d":
		if len(m.skills) > 0 {
			dir := m.skills[m.skillCursor].Dir
			if m.marked[dir] {
				delete(m.marked, dir)
			} else {
				m.marked[dir] = true
			}
		}
	case "enter":
		if len(m.markedDirs()) > 0 {
			m.skillMsg = ""
			m.screen = skillsConfirmScreen
		}
	}
	return m, nil
}

func (m *model) removeMarked() {
	removed, err := skill.Remove(m.env.Repo, m.markedDirs())
	var names []string
	for _, s := range removed {
		names = append(names, s.Dir)
		delete(m.marked, s.Dir)
	}
	m.skillFailed = err != nil
	switch {
	case err != nil && len(names) > 0:
		m.skillMsg = "removed " + strings.Join(names, ", ") + "; error: " + err.Error()
	case err != nil:
		m.skillMsg = "error: " + err.Error()
	default:
		m.skillMsg = "removed " + strings.Join(names, ", ") + " (uncommitted)"
	}
	m.loadSkills()
}

func (m *model) viewSkills(b *strings.Builder) {
	fmt.Fprintf(b, "%s %s\n\n", title.Render("skills"), dim.Render(skill.Root(m.env.Repo)))
	width := 0
	for _, s := range m.skills {
		width = max(width, len(s.Label()))
	}
	for i, s := range m.skills {
		cursor := "  "
		if i == m.skillCursor {
			cursor = accent.Render("> ")
		}
		box := dim.Render("[ ]")
		name := text.Render(fmt.Sprintf("%-*s", width, s.Label()))
		if m.marked[s.Dir] {
			box, name = red.Render("[d]"), red.Render(fmt.Sprintf("%-*s", width, s.Label()))
		}
		desc := ansi.Truncate(s.Description, max(m.width-width-8, 10), "…")
		b.WriteString(cursor + box + " " + name + "  " + dim.Render(desc) + "\n")
	}
	if len(m.skills) == 0 && m.skillErr == nil {
		b.WriteString(dim.Render("no skills") + "\n")
	}
	if m.skillErr != nil {
		b.WriteString("\n" + red.Render("error: "+m.skillErr.Error()) + "\n")
	}
	if m.skillMsg != "" {
		style := green
		if m.skillFailed {
			style = red
		}
		b.WriteString("\n" + style.Render(m.skillMsg) + "\n")
	}
	b.WriteString("\n")
	if m.screen == skillsConfirmScreen {
		n := len(m.markedDirs())
		noun := "skills"
		if n == 1 {
			noun = "skill"
		}
		b.WriteString(accent.Render(fmt.Sprintf("remove %d %s? (y/n)", n, noun)) + "\n")
		return
	}
	b.WriteString(dim.Render("d mark for removal · enter remove marked · esc back · q quit") + "\n")
}

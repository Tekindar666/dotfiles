package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/Tekindar666/dotfiles/tui/internal/module"
	"github.com/Tekindar666/dotfiles/tui/internal/plan"
	"github.com/Tekindar666/dotfiles/tui/internal/skill"
)

var (
	accent = lipgloss.NewStyle().Foreground(lipgloss.Color("#88C0D0")).Bold(true)
	text   = lipgloss.NewStyle().Foreground(lipgloss.Color("#D8DEE9"))
	dim    = lipgloss.NewStyle().Foreground(lipgloss.Color("#4C566A"))
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("#A3BE8C"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("#EBCB8B"))
	orange = lipgloss.NewStyle().Foreground(lipgloss.Color("#D08770"))
	red    = lipgloss.NewStyle().Foreground(lipgloss.Color("#BF616A"))
	title  = lipgloss.NewStyle().Foreground(lipgloss.Color("#2E3440")).Background(lipgloss.Color("#88C0D0")).Bold(true).Padding(0, 1)
)

type screen int

const (
	modulesScreen screen = iota
	planScreen
	confirmScreen
	skillsScreen
	skillsConfirmScreen
)

type model struct {
	env       *plan.Env
	picked    map[string]bool
	sel       module.Selection
	cursor    int
	screen    screen
	plan      plan.Plan
	lines     []string
	scroll    int
	width     int
	height    int
	err       error
	confirmed bool

	skills      []skill.Skill
	skillCursor int
	marked      map[string]bool
	skillMsg    string
	skillFailed bool
	skillErr    error
}

// Run shows the TUI and returns the confirmed plan, or ok=false when the user quits.
func Run(env *plan.Env, picked []string) (p plan.Plan, ok bool, err error) {
	m := &model{env: env, picked: map[string]bool{}, width: 80, height: 24}
	for _, name := range picked {
		m.picked[name] = true
	}
	m.resolve()
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return plan.Plan{}, false, err
	}
	fm := final.(*model)
	return fm.plan, fm.confirmed, nil
}

func (m *model) pickedNames() []string {
	var names []string
	for _, mod := range m.env.Modules {
		if m.picked[mod.Name] {
			names = append(names, mod.Name)
		}
	}
	return names
}

func (m *model) resolve() {
	m.sel, m.err = module.Resolve(m.env.Modules, m.env.Platform, m.pickedNames())
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.scroll = min(m.scroll, max(len(m.rows())-1, 0))
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case modulesScreen:
			return m.updateModules(key)
		case planScreen:
			return m.updatePlan(key)
		case skillsScreen, skillsConfirmScreen:
			return m.updateSkills(key)
		case confirmScreen:
			switch key {
			case "y":
				m.confirmed = true
				return m, tea.Quit
			case "n", "esc":
				m.screen = planScreen
			}
		}
	}
	return m, nil
}

func (m *model) updateModules(key string) (tea.Model, tea.Cmd) {
	mods := m.env.Modules
	switch key {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(mods)-1 {
			m.cursor++
		}
	case "space":
		mod := mods[m.cursor]
		if mod.Name != module.Core && mod.Available(m.env.Platform) {
			m.picked[mod.Name] = !m.picked[mod.Name]
			m.resolve()
		}
	case "enter":
		p, err := m.env.Build(m.pickedNames())
		if err != nil {
			m.err = err
			return m, nil
		}
		m.plan, m.lines, m.scroll, m.screen = p, p.Lines(), 0, planScreen
	case "s":
		m.marked, m.skillMsg, m.skillCursor, m.screen = map[string]bool{}, "", 0, skillsScreen
		m.loadSkills()
	}
	return m, nil
}

func (m *model) updatePlan(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.screen = modulesScreen
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.scroll > 0 {
			m.scroll--
		}
	case "down", "j":
		if m.scroll < len(m.rows())-1 {
			m.scroll++
		}
	case "enter":
		m.screen = confirmScreen
	}
	return m, nil
}

func (m *model) View() tea.View {
	var b strings.Builder
	switch m.screen {
	case modulesScreen:
		m.viewModules(&b)
	case skillsScreen, skillsConfirmScreen:
		m.viewSkills(&b)
	default:
		m.viewPlan(&b)
	}
	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m *model) viewModules(b *strings.Builder) {
	fmt.Fprintf(b, "%s %s\n\n", title.Render("dotfiles"), dim.Render(m.env.Platform+" · "+m.env.Home))
	width := 0
	for _, mod := range m.env.Modules {
		width = max(width, len(mod.Name))
	}
	for i, mod := range m.env.Modules {
		cursor := "  "
		if i == m.cursor {
			cursor = accent.Render("> ")
		}
		name := fmt.Sprintf("%-*s", width, mod.Name)
		desc := fmt.Sprintf("%-40s", mod.Description)
		if !mod.Available(m.env.Platform) {
			b.WriteString(cursor + dim.Render(fmt.Sprintf("[-] %s  %s  %s only", name, desc, mod.PlatformLabel())) + "\n")
			continue
		}
		box, note := m.checkbox(mod)
		row := fmt.Sprintf("%s %s  %s  %s  %s  %s",
			box, text.Render(name), dim.Render(desc), dim.Render(fmt.Sprintf("%-10s", mod.PlatformLabel())),
			m.pkgLabel(mod), m.linkLabel(mod))
		if note != "" {
			row += "  " + dim.Render(note)
		}
		b.WriteString(cursor + row + "\n")
	}
	if m.err != nil {
		b.WriteString("\n" + red.Render("error: "+m.err.Error()) + "\n")
	}
	b.WriteString("\n" + dim.Render("space toggle · enter plan · s skills · q quit") + "\n")
}

func (m *model) checkbox(mod *module.Module) (string, string) {
	switch {
	case mod.Name == module.Core:
		return green.Render("[*]"), "always on"
	case m.sel.RequiredBy[mod.Name] != "":
		return green.Render("[*]"), "required by " + m.sel.RequiredBy[mod.Name]
	case m.sel.Enabled[mod.Name]:
		return green.Render("[x]"), ""
	}
	return dim.Render("[ ]"), ""
}

func (m *model) pkgLabel(mod *module.Module) string {
	have, total, known := m.env.Pkgs.Count(mod, m.env.Platform)
	label := fmt.Sprintf("%-10s", fmt.Sprintf("pkgs %d/%d", have, total))
	switch {
	case total == 0:
		return dim.Render(fmt.Sprintf("%-10s", "no pkgs"))
	case !known:
		return yellow.Render(fmt.Sprintf("%-10s", "unknown"))
	case have == total:
		return green.Render(label)
	}
	return yellow.Render(label)
}

func (m *model) linkLabel(mod *module.Module) string {
	st := m.env.LinkState(mod.Name)
	label := fmt.Sprintf("links %s", st)
	switch st {
	case "ok":
		return green.Render(label)
	case "missing":
		return yellow.Render(label)
	case "old":
		return orange.Render(label)
	case "conflict":
		return red.Render(label)
	}
	return dim.Render(label)
}

func (m *model) viewPlan(b *strings.Builder) {
	header := strings.Join(wrapText(strings.Join(m.plan.Selection.Order, " "), m.width-7), "\n")
	fmt.Fprintf(b, "%s %s\n\n", title.Render("plan"), dim.Render(header))
	rows := m.rows()
	visible := max(m.height-strings.Count(header, "\n")-5, 1)
	end := min(m.scroll+visible, len(rows))
	for _, row := range rows[m.scroll:end] {
		b.WriteString(row + "\n")
	}
	if len(m.lines) == 0 {
		b.WriteString(dim.Render("nothing to do") + "\n")
	}
	b.WriteString("\n")
	if m.screen == confirmScreen {
		b.WriteString(accent.Render("Apply this plan? (y/n)") + "\n")
		return
	}
	b.WriteString(dim.Render(fmt.Sprintf("%d/%d · ↑/↓ scroll · enter apply · esc back · q quit", end, len(rows))) + "\n")
}

// rows wraps the plan lines to the window width so long commands stay fully visible.
func (m *model) rows() []string {
	return wrapRows(m.lines, m.width)
}

func wrapRows(lines []string, width int) []string {
	var rows []string
	for _, line := range lines {
		style := lineStyle(line)
		for _, row := range wrapText(line, width) {
			rows = append(rows, style.Render(row))
		}
	}
	return rows
}

// wrapText breaks only at spaces (ansi.Wrap also breaks after "-", which hides
// whether "--needed" is one word), and hard-wraps words longer than width.
func wrapText(s string, width int) []string {
	width = max(width, 1)
	var rows []string
	cur := ""
	for i, word := range strings.Split(s, " ") {
		switch {
		case i == 0:
			cur = word
		case ansi.StringWidth(cur)+1+ansi.StringWidth(word) <= width:
			cur += " " + word
		default:
			rows = append(rows, cur)
			cur = word
		}
		for ansi.StringWidth(cur) > width {
			rows = append(rows, ansi.Truncate(cur, width, ""))
			cur = ansi.TruncateLeft(cur, width, "")
		}
	}
	return append(rows, cur)
}

func lineStyle(line string) lipgloss.Style {
	kind, _, _ := strings.Cut(line, " ")
	switch kind {
	case "package":
		return accent
	case "backup", "replace-dir", "unlink":
		return orange
	case "repoint":
		return yellow
	case "link":
		return green
	}
	return text
}

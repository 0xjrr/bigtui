package app

import (
	"fmt"
	"strings"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Entries are shared by the picker, keyboard dispatch, help and shortcut bar.
type action struct {
	name, key string
	run       func(*model) tea.Cmd
}

func simple(fn func(*model)) func(*model) tea.Cmd {
	return func(m *model) tea.Cmd { fn(m); return nil }
}

func actions() []action {
	return []action{
		{"Command palette", "ctrl+p", simple((*model).palette)},
		{"Open SQL file", "ctrl+o", simple((*model).openFile)},
		{"Save SQL file", "alt+s", simple((*model).saveFile)},
		{"Save query in library", "", simple((*model).saveQuery)},
		{"Saved queries and folders", "alt+l", simple((*model).library)},
		{"Search run history", "alt+h", simple((*model).historyPicker)},
		{"Clear run history", "", simple((*model).clearHistory)},
		{"Pin or unpin tab", "alt+p", simple((*model).pinTab)},
		{"Reopen closed tab", "alt+t", simple((*model).reopenTab)},
		{"Undo", "ctrl+z", simple(func(m *model) { m.edit().restore(false) })},
		{"Redo", "ctrl+y", simple(func(m *model) { m.edit().restore(true) })},
		{"Format SQL", "alt+q", simple((*model).formatSQL)},
		{"Find text", "ctrl+f", simple((*model).findText)},
		{"Find next", "f3", simple((*model).findNext)},
		{"Replace all", "alt+r", simple((*model).replaceText)},
		{"Toggle line comments", "alt+/", simple(func(m *model) { m.edit().comment() })},
		{"Add cursor below", "alt+d", simple((*model).addCursor)},
		{"Run script", "ctrl+r", func(m *model) tea.Cmd { return m.execute("script") }},
		{"Run statement", "f5", func(m *model) tea.Cmd { return m.execute("statement") }},
		{"Run selection", "f8", func(m *model) tea.Cmd { return m.execute("selection") }},
		{"Cancel query", "f6", (*model).cancelRun},
		{"Billing limit", "f7", simple((*model).editLimit)},
		{"Search loaded resources", "ctrl+s", simple((*model).openSearch)},
		{"Search unloaded resources in project", "", (*model).discover},
		{"Refresh selected resource", "", (*model).refreshResource},
		{"Favorite or unfavorite resource", "alt+v", simple((*model).favorite)},
		{"Favorite resources", "", simple(func(m *model) { m.resources(true) })},
		{"Recent resources", "", simple(func(m *model) { m.resources(false) })},
		{"Copy qualified resource name", "", func(m *model) tea.Cmd { return copyText(m.resourceName()) }},
		{"Insert explicit column list", "alt+e", (*model).insertColumns},
		{"Visualize results", "alt+a", simple((*model).visualize)},
		{"Inspect cell", "alt+i", simple((*model).inspectCell)},
		{"Freeze columns through selection or unfreeze", "", simple((*model).freeze)},
		{"Search results on page", "", simple((*model).searchPage)},
		{"Filter rows on page", "", simple((*model).filterPage)},
		{"Sort page by column", "", simple((*model).sortPage)},
		{"Reset page sort and filter", "", simple((*model).resetPage)},
		{"Copy cell", "", func(m *model) tea.Cmd { return m.copyResults("cell") }},
		{"Copy row", "", func(m *model) tea.Cmd { return m.copyResults("row") }},
		{"Copy results on page", "", func(m *model) tea.Cmd { return m.copyResults("page") }},
		{"Copy full results", "", func(m *model) tea.Cmd { return m.copyResults("all") }},
		{"Export full results as CSV", "", simple(func(m *model) { m.exportFile("csv") })},
		{"Export full results as TSV", "", simple(func(m *model) { m.exportFile("tsv") })},
		{"Export full results as JSON", "", simple(func(m *model) { m.exportFile("json") })},
		{"Cancel export or catalog search", "", simple((*model).cancelTask)},
		{"New tab", "ctrl+n", simple((*model).addTab)},
		{"Close tab", "ctrl+w", simple((*model).closeTab)},
		{"Zoom results", "f4", simple((*model).maximize)},
		{"Toggle Explorer", "f9", simple(func(m *model) { m.togglePanel(focusProjects) })},
		{"Toggle history", "f10", simple(func(m *model) { m.togglePanel(focusHistory) })},
	}
}

func (m model) actions() []action {
	list := actions()
	for i, a := range list {
		if key, ok := m.bindings[actionID(a)]; ok {
			list[i].key = key
		}
	}
	return list
}

// Resolve hints by the original shortcut so swaps work in both directions.
func (m model) binding(original string) string {
	if len(m.bindings) > 0 {
		for _, a := range actions() {
			if a.key == original {
				if key, ok := m.bindings[actionID(a)]; ok {
					return key
				}
				break
			}
		}
	}
	return original
}

func (m model) label(original string) string {
	return shortcutCase.Replace(strings.ToUpper(m.binding(original)))
}

func (m *model) actionKey(key string) (tea.Cmd, bool) {
	for _, a := range m.actions() {
		if a.key == "" || key != a.key {
			continue
		}
		if (a.name == "Run script" || a.name == "Run statement" || a.name == "Run selection") && m.focus != focusEditor {
			return nil, false
		}
		m.closeCompletion()
		return a.run(m), true
	}
	return nil, false
}

type picker struct {
	title   string
	entries []action
	matches []int
	cursor  int
}

func (m *model) palette() { m.pick("COMMANDS", m.actions()[1:]) }

func (m *model) pick(title string, entries []action) {
	m.closeCompletion()
	m.picker = picker{title: title, entries: entries}
	m.input = newSearchInput()
	m.input.CharLimit = 0
	m.input.Placeholder = "Type to search…"
	m.input.Width = max(10, min(64, m.width-16))
	m.input.Focus()
	m.filterPicker()
}

func (m *model) filterPicker() {
	p := &m.picker
	p.matches = nil
	p.cursor = 0
	terms := strings.Fields(strings.ToLower(m.input.Value()))
	for i, a := range p.entries {
		s := strings.ToLower(a.name + " " + a.key)
		match := true
		for _, term := range terms {
			if !strings.Contains(s, term) {
				match = false
				break
			}
		}
		if match {
			p.matches = append(p.matches, i)
		}
	}
}

func (m *model) pickerKey(key tea.KeyMsg) tea.Cmd {
	p := &m.picker
	switch key.String() {
	case "esc", m.binding("ctrl+p"):
		m.picker = picker{}
	case "up":
		p.cursor = max(0, p.cursor-1)
	case "down":
		p.cursor = max(0, min(len(p.matches)-1, p.cursor+1))
	case "enter":
		if len(p.matches) > 0 {
			a := p.entries[p.matches[p.cursor]]
			m.picker = picker{}
			return a.run(m)
		}
	default:
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(key)
		m.filterPicker()
		return cmd
	}
	return nil
}

func (m model) pickerView() string {
	p := m.picker
	width := max(20, min(86, m.width-10))
	rows := max(1, min(11, m.height-12))
	count := fmt.Sprintf("%d matches", len(p.matches))
	if len(p.matches) == 1 {
		count = "1 match"
	}
	lines := []string{theme.Title(p.title) + theme.Dim("   "+count), "", m.input.View(), ""}
	start := max(0, p.cursor-rows+1)
	for i := start; i < min(start+rows, len(p.matches)); i++ {
		a := p.entries[p.matches[i]]
		label := ansi.Truncate(strings.Join(strings.Fields(a.name), " "), width-4-len(a.key), "…")
		line := label + strings.Repeat(" ", max(1, width-2-lipgloss.Width(label)-len(a.key))) + a.key
		if i == p.cursor {
			lines = append(lines, theme.Selected("▸ "+line))
		} else {
			lines = append(lines, theme.Bright("  "+line))
		}
	}
	if len(p.matches) == 0 {
		lines = append(lines, theme.Dim("  No matches"))
	}
	lines = append(lines, "", theme.Dim("↑ ↓ select    Enter choose    Esc close"))
	return m.centerBox(strings.Join(lines, "\n"), width)
}

func (m model) centerBox(body string, width int) string {
	box := theme.Box(true).Padding(1, 2).Width(width + 4).Render(body)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
}

var shortcutCase = strings.NewReplacer("CTRL+", "Ctrl+", "ALT+", "Alt+")

func (m model) actionHints(keys ...string) string {
	labels := map[string]string{}
	for _, a := range actions() {
		labels[a.key] = a.name
	}
	parts := []string{}
	for _, key := range keys {
		parts = append(parts, m.label(key)+" "+labels[key])
	}
	return strings.Join(parts, "  ")
}

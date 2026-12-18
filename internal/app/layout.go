package app

import (
	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type layout struct {
	explorer, history, editor, results            bool
	width, editorHeight, resultHeight, sideHeight int
}
type panels struct {
	compactPanel          *focus // temporary side panel in terminals narrower than 100 columns
	leftMode, rightMode   int    // -1 hidden, 0 automatic, 1 open
	leftWidth, rightWidth int
	maximized             bool
	previous              focus
}

func (m model) projectPanelWidth() int {
	if m.leftWidth > 0 {
		return clamp(m.leftWidth, 18, max(18, m.width/3))
	}
	return max(18, min(30, m.width/4))
}
func (m model) historyPanelWidth() int {
	if m.rightWidth > 0 {
		return clamp(m.rightWidth, 22, max(22, m.width/3))
	}
	return max(22, min(30, m.width/4))
}
func (m model) layout() layout {
	l := layout{editor: !m.maximized, results: true, width: m.width - 2, sideHeight: max(6, m.height-8)}
	if !m.maximized {
		l.explorer = m.leftMode > 0 || m.leftMode == 0 && m.width >= 100
		l.history = m.rightMode > 0 || m.rightMode == 0 && m.width >= 140
		if m.width < 100 {
			if m.compactPanel != nil {
				l.explorer, l.history = *m.compactPanel == focusProjects, *m.compactPanel == focusHistory
			} else if l.explorer {
				l.history = false
			}
		}
		if l.explorer {
			l.width -= m.projectPanelWidth() + 3
		}
		if l.history {
			l.width -= m.historyPanelWidth() + 3
		}
		l.editorHeight = clamp((m.height-11)/2, 3, 12)
		l.resultHeight = max(3, m.height-11-l.editorHeight)
	} else {
		l.resultHeight = l.sideHeight
	}
	l.width = max(10, l.width)
	return l
}
func (l layout) visible(f focus) bool {
	switch f {
	case focusProjects:
		return l.explorer
	case focusHistory:
		return l.history
	case focusEditor:
		return l.editor
	case focusResults:
		return true
	}
	return false
}
func (m *model) reflow() {
	if !m.layout().visible(m.focus) {
		m.focus = focusEditor
		if m.maximized {
			m.focus = focusResults
		}
	}
	for i := range m.tabs {
		m.resizeTab(i)
	}
	m.updateProjectScroll()
	m.applyFocus()
}
func (m *model) togglePanel(panel focus) {
	m.maximized = false
	if m.layout().visible(panel) {
		if m.width < 100 && m.compactPanel != nil {
			m.compactPanel = nil
		} else if panel == focusHistory {
			m.rightMode = -1
		} else {
			m.leftMode = -1
		}
		if m.focus == panel {
			m.focus = focusEditor
		}
	} else {
		m.openPanel(panel)
	}
	m.reflow()
}
func (m *model) openPanel(panel focus) {
	if m.width < 100 {
		m.compactPanel = &panel
	} else if panel == focusHistory {
		m.rightMode = 1
	} else {
		m.leftMode = 1
	}
	m.focus = panel
}

func (m *model) maximize() {
	if m.maximized {
		m.focus = m.previous
	} else {
		m.previous = m.focus
		m.focus = focusResults
	}
	m.maximized = !m.maximized
	m.reflow()
}
func (m *model) resizeSide(delta int) {
	switch m.focus {
	case focusProjects:
		m.setSideWidth(focusProjects, m.projectPanelWidth()+delta)
	case focusHistory:
		m.setSideWidth(focusHistory, m.historyPanelWidth()+delta)
	}
}

func (m *model) setSideWidth(panel focus, width int) {
	// Keep the other sidebar fixed. Both central panels use layout().width.
	switch panel {
	case focusProjects:
		width = clamp(width, 18, max(18, min(50, m.width/3)))
		if width == m.projectPanelWidth() {
			return
		}
		m.leftWidth = width
	case focusHistory:
		width = clamp(width, 22, max(22, min(50, m.width/3)))
		if width == m.historyPanelWidth() {
			return
		}
		m.rightWidth = width
	default:
		return
	}
	m.reflow()
}
func (m model) panelTitle(f focus) string {
	if m.focus == f {
		return theme.Title("▸ " + focusLabel(f))
	}
	return theme.Dim("  " + focusLabel(f))
}
func (m model) promptView() string {
	return m.centerBox(lipgloss.JoinVertical(lipgloss.Left, theme.Title(m.prompt), "", m.input.View(), "", theme.Dim("Enter confirm   Esc close")), max(16, min(76, m.width-10)))
}
func (m *model) ask(label, value string, done func(*model, string) tea.Cmd) {
	m.closeCompletion()
	m.prompt = label
	m.submit = done
	m.input = newSearchInput()
	m.input.CharLimit = 0
	m.input.Placeholder = ""
	m.input.Width = max(8, min(70, m.width-14))
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Focus()
}
func (m *model) promptKey(msg tea.KeyMsg) tea.Cmd {
	if m.prompt == findPrompt && msg.String() == "ctrl+r" {
		return m.replacement(m.input.Value())
	}
	switch msg.String() {
	case "esc":
		m.prompt = ""
		m.submit = nil
		return nil
	case "enter":
		fn := m.submit
		value := m.input.Value()
		m.prompt = ""
		m.submit = nil
		return fn(m, value)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

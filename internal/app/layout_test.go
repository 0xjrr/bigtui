package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
)

func TestTogglesZoomAndFocus(t *testing.T) {
	m := newMockModel()
	m.resize(80, 24)
	m, _ = press(m, tea.KeyF9)
	if m.focus != focusProjects || !m.layout().explorer {
		t.Fatal("Explorer not opened")
	}
	m, _ = press(m, tea.KeyDown)
	m, _ = press(m, tea.KeyF10)
	if m.focus != focusHistory || m.layout().explorer {
		t.Fatal("temporary panes overlapped")
	}
	m, _ = press(m, tea.KeyF4)
	if m.focus != focusResults || strings.Contains(m.View(), "QUERY EDITOR") {
		t.Fatal("results not maximized")
	}
	m, _ = press(m, tea.KeyF4)
	if m.focus != focusHistory || m.active != 1 {
		t.Fatal("lost prior selections")
	}
	m, _ = press(m, tea.KeyEscape)
	m, _ = press(m, tea.KeyF1)
	if !m.showHelp {
		t.Fatal("missing help")
	}
	m, _ = press(m, tea.KeyF1)
	m, _ = typeRunes(m, '?')
	if m.activeQueryTab().editor.Value() != "?" {
		t.Fatal("intercepted SQL parameter")
	}
}
func TestEditorWrapAndPopup(t *testing.T) {
	m := newMockModel()
	sql := strings.Repeat("SELECT '東京' /* SELECT */ FROM `project.events.customers`\n", 16) + "WHERE 東京 = SE"
	m.activeQueryTab().editor.SetValue(sql)
	for _, w := range []int{80, 99, 100, 139, 140} {
		m.resize(w, 24)
		m.refreshCompletion()
		v, b := m.workspaceView()
		if b.popup.Empty() || b.popup.Max.X > w || b.popup.Max.Y > 24 || lipgloss.Height(v) > 24 || lipgloss.Width(v) > w {
			t.Fatalf("popup at width %d: %v", w, b)
		}
		if m.activeQueryTab().editor.Value() != sql || !strings.Contains(m.tabView(), "customers") {
			t.Fatal("SQL or title changed")
		}
	}
	m, _ = press(m, tea.KeyF2)
	m, _ = typeRunes(m, 'N')
	m, _ = press(m, tea.KeyEnter)
	if !strings.Contains(m.tabView(), "1 N") {
		t.Fatal("rename lost")
	}
}

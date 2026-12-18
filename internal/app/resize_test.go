package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func dragEvent(m *model, x, y int, action tea.MouseAction) {
	m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: y, Action: action})
}

func TestDragSidePanels(t *testing.T) {
	for _, panel := range []focus{focusProjects, focusHistory} {
		for _, gap := range []int{0, 1} {
			m := newMockModel()
			m.resize(160, 50)
			m.addTab()
			m.edit().SetValue("SELECT 1")
			_, bounds := m.workspaceView()
			left, right := bounds.panels[focusProjects], bounds.panels[focusHistory]
			x, sign := left.Max.X-1+gap, 1
			if panel == focusHistory {
				x, sign = right.Min.X-gap, -1
			}
			initial := m.layout()
			dragEvent(&m, x, 6, tea.MouseActionPress)
			dragEvent(&m, x+sign*8, 19, tea.MouseActionMotion)
			if m.layout().width != initial.width-8 || m.layout().editorHeight != initial.editorHeight || m.layout().resultHeight != initial.resultHeight {
				t.Fatal("central panels must shrink together without changing heights")
			}
			dragEvent(&m, x+sign*6, 52, tea.MouseActionRelease)
			if m.drag != nil || m.layout().width != initial.width-6 {
				t.Fatalf("release did not end drag: %+v", m.layout())
			}
			for _, tab := range m.tabs {
				if tab.editor.width != initial.width-6 || tab.resultWidth != tab.editor.width {
					t.Fatal("tab reflow")
				}
			}
			view, after := m.workspaceView()
			for _, side := range []focus{focusProjects, focusHistory} {
				want := bounds.panels[side].Dx()
				if panel == side {
					want += 6
				}
				if after.panels[side].Dx() != want {
					t.Fatalf("side %d width", side)
				}
			}
			if lipgloss.Width(view) != 160 || m.activeQueryTab().editor.pos != 8 {
				t.Fatal("content shifted")
			}
			dragEvent(&m, 2, 6, tea.MouseActionMotion)
			if m.layout().width != initial.width-6 {
				t.Fatal("drag after release")
			}
		}
	}
}

func TestResizeBoundsAndKeys(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
		for _, side := range []focus{focusProjects, focusHistory} {
			m := newMockModel()
			m.resize(size[0], size[1])
			if !m.layout().visible(side) {
				m.togglePanel(side)
			}
			_, bounds := m.workspaceView()
			x, direction := bounds.panels[side].Max.X-1, 1
			if side == focusHistory {
				x, direction = bounds.panels[side].Min.X, -1
			}
			dragEvent(&m, x, 6, tea.MouseActionPress)
			dragEvent(&m, x+direction*200, 7, tea.MouseActionRelease)
			getWidth := func() int {
				if side == focusHistory {
					return m.historyPanelWidth()
				}
				return m.projectPanelWidth()
			}
			width := getWidth()
			if width != min(50, m.width/3) || lipgloss.Width(m.View()) > m.width {
				t.Fatalf("oversized at %v, width %d", size, width)
			}
			m.update(tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune("-")})
			if getWidth() != width-2 {
				t.Fatal("keyboard shrink")
			}
			m.update(tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune("=")})
			if getWidth() != width {
				t.Fatal("keyboard grow")
			}
			m.resize(160, 50)
			if getWidth() != width {
				t.Fatal("manual width changed on resize")
			}
		}
	}
}

func TestNoCentralDragOrModalResize(t *testing.T) {
	m := newMockModel()
	m.resize(160, 50)
	before := m.layout()
	_, b := m.workspaceView()
	for _, panel := range []focus{focusEditor, focusResults} {
		box := b.panels[panel]
		dragEvent(&m, box.Min.X, box.Max.Y-1, tea.MouseActionPress)
		dragEvent(&m, 80, 10, tea.MouseActionMotion)
		dragEvent(&m, 80, 10, tea.MouseActionRelease)
	}
	m.showHelp = true
	dragEvent(&m, b.panels[focusProjects].Max.X, 7, tea.MouseActionPress)
	dragEvent(&m, 50, 7, tea.MouseActionRelease)
	if m.layout() != before || m.drag != nil {
		t.Fatal("unexpected resize")
	}
}

func TestDividerInset(t *testing.T) {
	m := newMockModel()
	m.resize(160, 50)
	_, b := m.workspaceView()
	for _, panel := range []focus{focusProjects, focusHistory} {
		box := b.panels[panel]
		divider := m.divider(panel, m.layout().sideHeight)
		if lipgloss.Width(divider) != 1 || lipgloss.Height(divider) != box.Dy()-1 || !strings.HasPrefix(divider, "\n\n") || strings.Count(divider, "│") != box.Dy()-3 {
			t.Fatal("divider should span only the interior rows")
		}
	}
}

func TestCompactPanelsPreservePreferredLayout(t *testing.T) {
	m := newMockModel()
	m.leftMode, m.rightMode = -1, 1
	m.resize(80, 24)
	m.moveFocus(1)
	if !m.layout().history || m.layout().explorer {
		t.Fatal("Tab reset panel settings")
	}
	m.togglePanel(focusProjects)
	if m.layout().history || !m.layout().explorer {
		t.Fatal("temporary Explorer unavailable")
	}
	m.moveFocus(1)
	if !m.layout().history || m.layout().explorer {
		t.Fatal("temporary panel replaced preferred layout")
	}
	m.resize(160, 50)
	if !m.layout().history || m.layout().explorer {
		t.Fatal("resize lost preferences")
	}
}

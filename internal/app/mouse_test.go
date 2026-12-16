package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func clickPanel(m model, x, y int) model {
	m, _ = send(m, tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	return m
}

func TestClickFocusTracksRenderedPanelsAfterResize(t *testing.T) {
	m := newMockModel()
	for _, size := range [][2]int{{160, 50}, {120, 40}, {80, 24}, {100, 30}, {140, 40}} {
		width, height := size[0], size[1]
		m, _ = send(m, tea.WindowSizeMsg{Width: width, Height: height})
		for _, click := range []struct {
			x, y int
			want focus
		}{
			{1, 4, focusProjects}, // Explorer title
			{width / 2, 6, focusEditor},
			{width - 1, 8, focusHistory}, // right border
			{width / 2, height - 9, focusResults},

			{width - 4, 9, focusHistory},
			{width / 2, 4, focusEditor},
		} {
			if !m.layout().visible(click.want) {
				continue
			}
			m = clickPanel(m, click.x, click.y)
			if m.focus != click.want || m.activeQueryTab().editor.Focused() != (click.want == focusEditor) {
				t.Fatalf("%dx%d click at (%d,%d) focused %s, want %s", width, height, click.x, click.y, focusLabel(m.focus), focusLabel(click.want))
			}
		}
	}
}

func TestClickFocusPreservesSelectionAndKeyboardNavigation(t *testing.T) {
	m := newMockModel()
	m.resize(150, 40)
	m.activeQueryTab().editor.SetValue("SELECT 1")
	m.recordQuery()
	m.activeQueryTab().editor.SetValue("SELECT 2")
	m.setResult(0, bigqueryResult())
	m.moveResultColumn(2)
	m = clickPanel(m, 140, 7)
	if m.focus != focusHistory || m.activeQueryTab().editor.Value() != "SELECT 2" {
		t.Fatal("click loaded a history entry")
	}
	m, _ = press(m, tea.KeyShiftTab)
	if m.focus != focusResults || m.activeQueryTab().resultColumn != 2 {
		t.Fatal("Shift+Tab lost the results selection")
	}
	m = clickPanel(m, 10, 7)
	m, _ = press(m, tea.KeyDown)
	if m.active != 1 {
		t.Fatal("arrow key did not reach Explorer")
	}
	m, _ = press(m, tea.KeyTab)
	if m.focus != focusEditor {
		t.Fatal("Tab did not continue from clicked panel")
	}
	m = clickPanel(m, 52, 19)
	m = clickPanel(m, 60, 8)
	m, _ = typeRunes(m, '3')
	if m.activeQueryTab().editor.Value() != "SELECT 23" {
		t.Fatal("returning to editor lost cursor or keyboard focus")
	}
}

func TestMouseIgnoresNonClicksGapsAndOverlays(t *testing.T) {
	m := newMockModel()
	m.resize(150, 40)
	for _, msg := range []tea.MouseMsg{
		{X: 7, Y: 7, Button: tea.MouseButtonLeft, Action: tea.MouseActionMotion},
		{X: 7, Y: 7, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease},
		{X: 7, Y: 7, Button: tea.MouseButtonRight},
		{X: 7, Y: 7, Button: tea.MouseButtonWheelDown},
	} {
		m, _ = send(m, msg)
		if m.focus != focusEditor {
			t.Fatalf("focus changed on %v", msg)
		}
	}
	for _, point := range [][2]int{{32, 8}, {117, 12}, {2, 0}, {60, 38}, {-1, 8}, {150, 9}} {
		m = clickPanel(m, point[0], point[1])
		if m.focus != focusEditor {
			t.Fatalf("focus changed outside panels at %v", point)
		}
	}
	for _, flag := range []*bool{&m.showHelp, &m.searchOpen, &m.showInfo} {
		*flag = true
		m = clickPanel(m, 10, 9)
		if m.focus != focusEditor || !*flag {
			t.Fatal("click passed through a modal")
		}
		*flag = false
	}
	m, _ = typeRunes(m, 's')
	_, bounds := m.workspaceView()
	if bounds.popup.Empty() {
		t.Fatal("expected a completion popup")
	}
	m = clickPanel(m, bounds.popup.Min.X+1, bounds.popup.Max.Y-1)
	if !m.completionOpen || m.focus != focusEditor {
		t.Fatal("click passed through suggestions")
	}
	m = clickPanel(m, 10, 9)
	if m.completionOpen || m.focus != focusProjects {
		t.Fatal("clicking another panel did not dismiss suggestions")
	}
}

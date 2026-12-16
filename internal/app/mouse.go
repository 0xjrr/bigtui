package app

import (
	"image"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *model) handleMouse(msg tea.MouseMsg) {
	if msg.Action != tea.MouseActionPress || msg.Button != tea.MouseButtonLeft {
		return
	}
	if m.write.start != nil {
		_, run, cancel := m.writeView()
		point := image.Pt(msg.X, msg.Y)
		switch {
		case point.In(run):
			m.write.run = true
		case point.In(cancel):
			m.write.run = false
		}
		return
	}
	if m.prompt != "" || m.showInfo || m.searchOpen || m.showHelp || !image.Pt(msg.X, msg.Y).In(image.Rect(0, 0, m.width, m.height)) {
		return
	}
	view, bounds := m.workspaceView()
	// Bubble Tea discards the top lines when the terminal is too short.
	point := image.Pt(msg.X, msg.Y+max(0, lipgloss.Height(view)-m.height))
	if point.In(bounds.popup) {
		return
	}
	for index, box := range bounds.panels {
		if point.In(box) {
			m.focus = focus(index)
			m.applyFocus()
			return
		}
	}
}

package app

import tea "github.com/charmbracelet/bubbletea"

// vimKey handles editor navigation only. Modified shortcuts still go through
// the command registry and dialogs retain their own text input handling.
func (m *model) vimKey(msg tea.KeyMsg) bool {
	e := &m.activeQueryTab().editor
	if msg.Type == tea.KeyEsc {
		m.closeCompletion()
		e.cursors, e.selecting = nil, false
		if !m.normal {
			if start, _ := e.lineRange(); e.pos > start {
				e.pos--
			}
			m.normal = true
		}
		return true
	}
	if !m.normal || msg.Alt {
		return false
	}
	if msg.Paste {
		return true
	}
	var key tea.KeyType
	switch msg.String() {
	case "i":
		m.normal = false
		return true
	case "a", "A":
		_, end := e.lineRange()
		if msg.String() == "A" {
			e.pos = end
		} else {
			e.pos = min(end, e.pos+1)
		}
		m.normal = false
		return true
	case "h":
		key = tea.KeyLeft
	case "j":
		key = tea.KeyDown
	case "k":
		key = tea.KeyUp
	case "l":
		key = tea.KeyRight
	case "0":
		key = tea.KeyHome
	case "$":
		key = tea.KeyEnd
	case "x":
		key = tea.KeyDelete
	case "u":
		e.restore(false)
		return true
	case "enter", " ", "backspace", "delete", "ctrl+v", "ctrl+d", "ctrl+k", "ctrl+u", "ctrl+h":
		return true
	default:
		return msg.Type == tea.KeyRunes
	}
	*e, _ = e.Update(tea.KeyMsg{Type: key})
	return true
}

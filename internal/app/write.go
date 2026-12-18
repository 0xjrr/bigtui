package app

import (
	"image"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type writeConfirmation struct {
	start func(*model) tea.Cmd
	run   bool // The zero value always selects Cancel.
}

func (m *model) writeKey(key string) tea.Cmd {
	switch key {
	case "tab", "shift+tab":
		m.write.run = !m.write.run
	case "left":
		m.write.run = true
	case "right":
		m.write.run = false
	case "enter", "esc":
		choice := m.write
		m.write = writeConfirmation{}
		if key == "enter" && choice.run {
			return choice.start(m)
		}
		m.status = "Query not submitted"
	}
	return nil
}

func writeButton(label string, selected bool) string {
	style := lipgloss.NewStyle().Bold(true)
	if selected {
		return style.Foreground(theme.Current.Panel).Background(theme.Current.Accent).Render(" ▸ " + label + "  ")
	}
	return style.Foreground(theme.Current.Ink).Background(theme.Current.Panel).Render("   " + label + "  ")
}

// Render the button row and compute its hit targets from the same dimensions.
func (m model) writeView() (string, image.Rectangle, image.Rectangle) {
	run := writeButton("Run", m.write.run)
	cancel := writeButton("Cancel", !m.write.run)
	buttons := run + "  " + cancel
	width := max(lipgloss.Width(buttons), min(54, m.width-4))
	center := lipgloss.NewStyle().Width(width).Align(lipgloss.Center)
	header := center.Render(theme.Title("Write operation") + "\n\n" +
		theme.Bright("This query may change data or resources.") + "\n" +
		theme.Dim("Billing project · ") + theme.Strong(m.billingProjectID()))
	hint := center.Render(theme.Dim("← → or Tab choose    Enter confirm    Esc cancel"))
	body := header + "\n\n" + lipgloss.PlaceHorizontal(width, lipgloss.Center, buttons) + "\n\n" + hint
	box := theme.Box(true).Padding(1, 0).Render(body)
	w, h := lipgloss.Size(box)
	x := max(0, (m.width-w)/2) + 1 + (width-lipgloss.Width(buttons))/2
	// Bubble Tea clips the top rows when a terminal is too short.
	top := max(0, (m.height-h)/2) - max(0, h-m.height)
	y := top + 2 + lipgloss.Height(header) + 1
	left := boxBounds(x, y, run)
	right := boxBounds(left.Max.X+2, y, cancel)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box), left, right
}

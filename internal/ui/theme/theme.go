package theme

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type palette struct {
	Keyword, Literal, Error, Accent, Ink, Muted, Panel, Border lipgloss.TerminalColor
}

var dark = palette{
	lipgloss.Color("#8ec9ff"), lipgloss.Color("#8bd5b5"), lipgloss.Color("#ff8787"), lipgloss.Color("#f4b860"),
	lipgloss.Color("#eef0f2"), lipgloss.Color("#89919a"), lipgloss.Color("#20262b"), lipgloss.Color("#3a444c"),
}
var light = palette{
	lipgloss.Color("#1248a1"), lipgloss.Color("#006449"), lipgloss.Color("#b11931"), lipgloss.Color("#914000"),
	lipgloss.Color("#192536"), lipgloss.Color("#526176"), lipgloss.Color("#e5edf7"), lipgloss.Color("#8697ad"),
}
var terminal = palette{
	lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{},
	lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{},
}

var Current = dark

// Use selects the process palette once, before the terminal program starts.
func Use(name string) error {
	switch name {
	case "dark":
		Current = dark
	case "light":
		Current = light
	case "terminal":
		Current = terminal
	default:
		return fmt.Errorf("unknown theme %q (choose dark, light or terminal)", name)
	}
	return nil
}

// MapColor keeps background features quieter than query markers even on
// terminals that ignore the faint text attribute.
func MapColor(darkColor, lightColor string) lipgloss.TerminalColor {
	switch Current {
	case terminal:
		return lipgloss.NoColor{}
	case light:
		return lipgloss.Color(lightColor)
	default:
		return lipgloss.Color(darkColor)
	}
}

func Cursor() lipgloss.Style {
	if Current == terminal {
		return lipgloss.NewStyle().Reverse(true)
	}
	return lipgloss.NewStyle().Foreground(Current.Panel).Background(Current.Accent)
}

func Title(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Accent).Bold(true).Render(value)
}

func Selected(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Accent).Bold(true).Render(value)
}

func Emphasis(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Accent).Render(value)
}

func Dim(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Muted).Render(value)
}

func Bright(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Ink).Render(value)
}

func Strong(value string) string {
	return lipgloss.NewStyle().Foreground(Current.Ink).Bold(true).Render(value)
}

func Box(focused bool) lipgloss.Style {
	color := Current.Border
	if focused {
		color = Current.Accent
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color)
}

func Modal(width, height int) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Current.Accent).
		Padding(2)
}

// Canvas keeps the light palette readable on a dark terminal. Reapply the
// base colors after each styled span and reset them at each row boundary.
func Canvas(view string, width, height int) string {
	if Current != light || lipgloss.ColorProfile() == termenv.Ascii || width <= 0 || height <= 0 {
		return view
	}
	const reset = "\x1b[0m"
	sample := lipgloss.NewStyle().Foreground(light.Ink).Background(lipgloss.Color("#f7f9fc")).Render(" ")
	base, _, _ := strings.Cut(sample, " ")
	rows := strings.Split(view, "\n")
	for len(rows) < height {
		rows = append(rows, "")
	}
	for i, row := range rows {
		pad := strings.Repeat(" ", max(0, width-lipgloss.Width(row)))
		rows[i] = base + strings.ReplaceAll(row, reset, reset+base) + pad + reset
	}
	return strings.Join(rows, "\n")
}

func Monochrome() bool { return lipgloss.ColorProfile() == termenv.Ascii }

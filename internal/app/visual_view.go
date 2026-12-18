package app

import (
	"fmt"
	"strings"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/0xjrr/bigtui/internal/visual"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m model) visualSidebar() int { return clamp(m.width/4, 23, 32) }

func (v *visualization) listStart(height int) int {
	count := height - 2
	return max(0, min(v.cursor-count/2, len(v.choices())-count))
}

func quantity(n int, singular string) string {
	suffix := "s"
	if n == 1 {
		suffix = ""
	}
	return fmt.Sprintf("%d %s%s", n, singular, suffix)
}

func (v *visualization) sideView(width, height int) string {
	rows := make([]string, height)
	active := func(label string) string {
		return lipgloss.NewStyle().Bold(true).Foreground(theme.Current.Accent).Background(theme.Current.Panel).Width(width).Render("▸ " + ansi.Truncate(label, width-2, "…"))
	}
	if v.choosing {
		rows[0] = theme.Title("CHOOSE COLUMN")
		rows[1] = theme.Dim(fieldNames[v.mode][v.field])
		opts := v.choices()
		start := v.listStart(height)
		for i := start; i < min(len(opts), start+height-2); i++ {
			label := v.columnName(opts[i])
			rows[2+i-start] = theme.Bright("  " + ansi.Truncate(label, width-2, "…"))
			if i == v.cursor {
				rows[2+i-start] = active(label)
			}
		}
	} else {
		rows[0] = theme.Title("COLUMNS")
		for i, name := range fieldNames[v.mode] {
			y := 2 + 3*i
			rows[y] = theme.Dim(ansi.Truncate(name, width, "…"))
			rows[y+1] = theme.Bright("  " + ansi.Truncate(v.fieldName(i), width-2, "…"))
			if v.field == i {
				rows[y+1] = active(v.fieldName(i))
			}
		}
		rows[7] = theme.Dim(strings.Repeat("─", width))
		if len(v.data) > 0 {
			d := v.data[v.selected]
			rows[8] = theme.Title(fmt.Sprintf("ROW %d", v.rows[d.Row]))
			label := d.Label
			if v.mode == scatterMode {
				label = v.fieldName(0) + "  " + d.Label
			}
			rows[9] = theme.Strong(ansi.Truncate(label, width, "…"))
			if v.mode == mapMode {
				rows[10] = theme.Emphasis(d.Shape.Kind)
				parts, holes, vertices := len(d.Shape.Parts), 0, 0
				for _, p := range d.Shape.Parts {
					holes += len(p.Paths) - 1
					for _, path := range p.Paths {
						vertices += len(path)
					}
				}
				rows[11] = quantity(parts, "part") + " · " + quantity(vertices, "node")
				if holes > 0 {
					rows[12] = quantity(holes, "polygon hole")
				}
				if height > 16 {
					p := d.Shape.Parts[0].Paths[0][0]
					rows[14] = theme.Dim("First vertex")
					rows[15] = fmt.Sprintf("Lon  %.5f°", p.X)
					rows[16] = fmt.Sprintf("Lat  %.5f°", p.Y)
					if height >= 21 && !v.camera.Solo && visual.DensePoints(v.data) {
						rows[18] = theme.Title("POINTS PER CELL")
						rows[19] = visual.DensityLegend()
						rows[20] = theme.Emphasis("◆ Selected")
					} else if !v.camera.Plain && height >= 24 {
						rows[18] = theme.Title("LOCAL MAP")
						copy(rows[19:], visual.Legend())
					}
				}
			} else {
				rows[10] = theme.Emphasis(ansi.Truncate(v.fieldName(1), width, "…"))
				rows[11] = theme.Strong(visual.Number(d.Y))
				if height >= 16 {
					lo, hi := d.Y, d.Y
					for _, item := range v.data {
						lo, hi = min(lo, item.Y), max(hi, item.Y)
					}
					rows[13] = theme.Dim("Page range")
					rows[14] = "Min  " + visual.Number(lo)
					rows[15] = "Max  " + visual.Number(hi)
				}
			}
		}
	}
	for i := range rows {
		rows[i] = ansi.Truncate(rows[i], width, "…")
	}
	return strings.Join(rows, "\n")
}

func (v *visualization) plotView(width, height int) string {
	title := v.fieldName(1) + " by " + v.fieldName(0)
	note := "One bar per row"
	switch v.mode {
	case mapMode:
		title = v.fieldName(0) + "  ·  " + v.fieldName(1)
		level := v.camera.Zoom
		factor := fmt.Sprintf("%d×", 1<<max(0, level))
		if level < 0 {
			factor = fmt.Sprintf("1/%d×", 1<<(-level))
		}
		note = "All shapes  ·  " + factor
		if v.camera.Solo {
			note = "Single row  ·  " + factor
		}
		if v.camera.World {
			note = "World  ·  " + factor
		}
	case lineMode:
		note = "Page order"
		if v.numericX {
			note = "Numeric X · page order"
		}
	case scatterMode:
		note = "X × Y"
	}
	title = ansi.Truncate(title, max(6, width-lipgloss.Width(note)-2), "…")
	heading := theme.Strong(title) + strings.Repeat(" ", max(1, width-lipgloss.Width(title+note))) + theme.Dim(note)
	h := height - 2
	var rows []string
	if len(v.data) == 0 {
		msg := "Choose a numeric value column, or return to Results and select a different page."
		if v.mode == mapMode {
			msg = "Choose a GEOGRAPHY, WKT or GeoJSON column. Empty geometries have no coordinates."
		}
		body := lipgloss.NewStyle().Width(max(10, width-4)).Align(lipgloss.Center).Render(theme.Title("No plottable rows") + "\n\n" + msg)
		return heading + "\n\n" + lipgloss.Place(width, h, lipgloss.Center, lipgloss.Center, body)
	}
	switch v.mode {
	case mapMode:
		rows = visual.Map(v.data, v.selected, width, h, v.camera)
	case barMode:
		rows = visual.Bars(v.data, v.selected, width, h)
	default:
		rows = visual.Plot(v.data, v.selected, width, h, v.mode == lineMode, v.numericX)
	}
	return heading + "\n\n" + strings.Join(rows, "\n")
}

func (m model) visualView() string {
	if m.width < 64 || m.height < 20 {
		return ansi.Truncate("Resize to 64 × 20 for charts · Esc back", m.width, "…")
	}
	v := m.viz
	left, h := m.visualSidebar(), m.height-6
	right := m.width - left - 1
	scope := fmt.Sprintf("Current page  ·  %d visible / %d total", len(v.rows), v.result.Total)
	if v.result.Total == 0 {
		scope = fmt.Sprintf("Current page  ·  %d visible", len(v.rows))
	}
	header := theme.Strong(" BIGTUI") + theme.Dim("  /  ") + theme.Title("VISUALIZE")
	scope = ansi.Truncate(scope, m.width-lipgloss.Width(header)-2, "…")
	header += strings.Repeat(" ", max(1, m.width-lipgloss.Width(header+scope)-1)) + theme.Dim(scope)
	tabs := " "
	for i, name := range plotNames {
		label := fmt.Sprintf(" %d %-9s", i+1, name)
		if i == v.mode {
			tabs += theme.Cursor().Bold(true).Render("▸" + label[1:])
		} else {
			tabs += theme.Dim(label)
		}
	}
	if v.mode == mapMode {
		hint := "B basemap  W world"
		if m.width >= 100 {
			hint += "  Drag to pan"
		}
		if m.width >= 124 {
			hint += "  Shift+arrows pan"
		}
		tabs += theme.Dim(ansi.Truncate(hint, m.width-50, "…"))
	}
	box := func(body string, width int, focus bool) string {
		return theme.Box(focus).Width(width-2).Height(h).Padding(0, 1).Render(body)
	}
	sidebar := box(v.sideView(left-4, h), left, true)
	chart := box(v.plotView(right-4, h), right, false)
	count := len(v.data)
	if v.mode == mapMode && v.camera.Solo && count > 0 {
		count = 1
	}
	status := fmt.Sprintf(" %d plotted  ·  %d skipped", count, v.skipped)
	if v.limited > 0 {
		status += fmt.Sprintf("  ·  %d over size limit", v.limited)
	}
	if len(v.data) > 0 {
		symbol := "◆"
		if v.mode == barMode {
			symbol = "▸"
		}
		status += fmt.Sprintf("    %s %d of %d", symbol, v.selected+1, len(v.data))
	}
	if v.mode == mapMode {
		if v.camera.Solo {
			status += "   F show all"
		} else {
			status += "   F isolate"
		}
		status += "  +/− zoom  0 fit"
		if !v.camera.Plain && m.width >= 116 {
			status += "    Natural Earth · geoBoundaries"
		}
	}
	keys := " 1–4 view  Tab field  ← → change  Enter list  ↑ ↓ row  Esc back"
	if v.choosing {
		keys = " ↑ ↓ choose column   Enter apply   Esc cancel"
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, tabs, lipgloss.JoinHorizontal(lipgloss.Top, sidebar, " ", chart), theme.Dim(ansi.Truncate(status, m.width, "…")), theme.Bright(ansi.Truncate(keys, m.width, "…")))
}

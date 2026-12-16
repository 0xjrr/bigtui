package grid

import (
	"strings"

	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/charmbracelet/lipgloss"
)

const previewColumnWidth = 18

var singleLine = strings.NewReplacer("\n", " ", "\t", " ", "\r", " ")

// ColumnAt returns the cell containing x, excluding the gaps between cells.
func ColumnAt(widths []int, x int) int {
	for col, width := range widths {
		if x < 0 {
			break
		}
		if x < width {
			return col
		}
		x -= width + 2
	}
	return -1
}

func Cell(value string, width int) string {
	value = text.Truncate(singleLine.Replace(value), width)
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}

func Row(values []string, widths []int) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		value := ""
		if i < len(values) {
			value = values[i]
		}
		parts[i] = Cell(value, w)
	}
	return strings.TrimRight(strings.Join(parts, "  "), " ")
}

func Separator(widths []int) string {
	parts := make([]string, len(widths))
	for index, width := range widths {
		parts[index] = strings.Repeat("-", width)
	}
	return strings.Join(parts, "  ")
}

func Window(values []string, start, end int) []string {
	window := make([]string, end-start)
	for index := range window {
		if start+index < len(values) {
			window[index] = values[start+index]
		}
	}
	return window
}

func Preview(columns []string, rows [][]string) []string {
	if len(columns) == 0 {
		return nil
	}
	widths := PreviewWidths(columns, rows)
	lines := []string{"  " + Row(columns, widths), "  " + Separator(widths)}
	for _, row := range rows {
		lines = append(lines, "  "+Row(row, widths))
	}
	return lines
}

func PreviewWidths(columns []string, rows [][]string) []int {
	widths := make([]int, len(columns))
	for index, column := range columns {
		widths[index] = min(previewColumnWidth, max(4, lipgloss.Width(column)))
	}
	for _, row := range rows {
		for index, value := range row {
			if index >= len(widths) {
				continue
			}
			widths[index] = min(previewColumnWidth, max(widths[index], lipgloss.Width(value)))
		}
	}
	return widths
}

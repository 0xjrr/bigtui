package app

import (
	"fmt"
	"strings"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/ui/grid"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
)

const (
	rowNumberWidth       = 5
	resultColumnMaxWidth = 20
	resultColumnMinWidth = 8
)

func (m *model) setResult(tabIndex int, result bigquery.Result) {
	tab := &m.tabs[tabIndex]
	tab.result = result
	tab.resultRow, tab.resultColumn = 0, 0
	tab.columnWidths = resultColumnWidths(result)
}

func (m *model) moveResultRow(direction int) {
	tab := m.activeQueryTab()
	if len(tab.result.Rows) == 0 {
		return
	}
	tab.resultRow = clamp(tab.resultRow+direction, 0, len(tab.result.Rows)-1)
}

func (m *model) moveResultColumn(direction int) {
	tab := m.activeQueryTab()
	if len(tab.result.Columns) == 0 {
		return
	}
	tab.resultColumn = clamp(tab.resultColumn+direction, 0, len(tab.result.Columns)-1)
}

func (m model) resultView() string {
	height := max(3, m.tabs[m.activeTab].resultHeight)
	width := max(10, m.tabs[m.activeTab].resultWidth)
	box := theme.Box(m.focus == focusResults).Width(width).Height(height).Render(m.renderResults())
	return lipgloss.JoinVertical(lipgloss.Left, theme.Title("RESULTS"), box)
}

func (m model) renderResults() string {
	tab := m.tabs[m.activeTab]
	if len(tab.result.Columns) == 0 {
		return "Result"
	}
	widths := tab.columnWidths
	offset, end := visibleResultColumns(tab, widths)
	padding := strings.Repeat(" ", rowNumberWidth)
	lines := []string{
		padding + grid.Row(tab.result.Columns[offset:end], widths[offset:end]),
		padding + grid.Separator(widths[offset:end]),
	}
	start, stop := visibleResultRows(tab)
	for index := start; index < stop; index++ {
		values := grid.Window(tab.result.Rows[index].Values, offset, end)
		line := fmt.Sprintf("%4d ", index+1) + grid.Row(values, widths[offset:end])
		if tab.resultRow == index {
			line = theme.Emphasis(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func resultColumnWidths(result bigquery.Result) []int {
	widths := make([]int, len(result.Columns))
	for index, column := range result.Columns {
		widths[index] = max(resultColumnMinWidth, min(resultColumnMaxWidth, lipgloss.Width(column)))
		for _, row := range result.Rows {
			if widths[index] == resultColumnMaxWidth {
				break
			}
			if index >= len(row.Values) {
				continue
			}
			widths[index] = max(widths[index], min(resultColumnMaxWidth, lipgloss.Width(row.Values[index])))
		}
	}
	return widths
}

func visibleResultColumns(tab queryTab, widths []int) (int, int) {
	offset := tab.resultColumn
	available := tab.resultWidth - rowNumberWidth
	used := 0
	end := offset
	for end < len(widths) && used+widths[end] <= available {
		used += widths[end] + 2
		end++
	}
	if end == offset {
		end++
	}
	return offset, end
}

func visibleResultRows(tab queryTab) (int, int) {
	viewport := max(1, tab.resultHeight-2)
	start := 0
	if tab.resultRow >= viewport {
		start = tab.resultRow - viewport + 1
	}
	return start, min(len(tab.result.Rows), start+viewport)
}

func clamp(value, low, high int) int {
	return min(max(value, low), high)
}

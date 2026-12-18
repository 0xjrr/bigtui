package app

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/ui/grid"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	resultColumnMaxWidth = 20
	resultColumnMinWidth = 8
)

func (m *model) setResult(tabIndex int, result bigquery.Result) {
	tab := &m.tabs[tabIndex]
	tab.resultTools = resultTools{sortColumn: -1, frozen: tab.frozen}
	tab.result = result
	tab.resultRow, tab.resultColumn = 0, 0
	tab.resultTop, tab.resultLeft = 0, 0
	tab.columnWidths = resultColumnWidths(result)
}

func (m *model) moveResultRow(direction int) {
	tab := m.activeQueryTab()
	if len(tab.result.Rows) == 0 {
		return
	}
	tab.resultRow = clamp(tab.resultRow+direction, 0, len(tab.result.Rows)-1)
	tab.resultTop, _ = visibleResultRows(*tab)
}

func (m *model) moveResultColumn(direction int) {
	tab := m.activeQueryTab()
	if len(tab.result.Columns) == 0 {
		return
	}
	tab.resultColumn = clamp(tab.resultColumn+direction, 0, len(tab.result.Columns)-1)
	tab.resultLeft, _ = visibleResultColumns(*tab, tab.columnWidths)
}

func (m model) resultView() string {
	height := max(3, m.tabs[m.activeTab].resultHeight)
	width := max(10, m.tabs[m.activeTab].resultWidth)
	box := theme.Box(m.focus == focusResults).Width(width).Height(height).Render(m.renderResults())
	title := m.panelTitle(focusResults)
	t := m.activeQueryTab()
	if t.source != nil {
		title += theme.Dim(fmt.Sprintf("   Page view · %d/%d rows", len(t.result.Rows), len(t.source.Rows)))
	} else if n := len(t.result.Rows); n > 0 {
		title += theme.Dim(fmt.Sprintf("   %d–%d of %d", t.result.Offset+1, t.result.Offset+uint64(n), max(t.result.Total, uint64(n))))
	}
	if t.frozen > 0 {
		title += theme.Dim(fmt.Sprintf("   Frozen · %d", t.frozen))
	}
	return lipgloss.JoinVertical(lipgloss.Left, ansi.Truncate(title, width+2, "…"), box)
}

func (t queryTab) rowNumberWidth() int {
	return 2 + max(3, len(strconv.FormatUint(max(t.result.Total, t.result.Offset+uint64(len(t.result.Rows))), 10)))
}

func (m model) renderResults() string {
	tab := m.tabs[m.activeTab]
	if len(tab.result.Columns) == 0 {
		if tab.firstPageFailed {
			return theme.Dim("  Job completed · PgDn to retry loading results")
		}
		if tab.running() {
			return theme.Emphasis("  Running…")
		}
		if len(tab.history) > 0 {
			r := tab.history[len(tab.history)-1]
			return theme.Dim("  Job " + r.status + " · no results")
		}
		return theme.Dim("  Run SQL to see results here")
	}
	cols, widths := tab.displayColumns()
	headers := make([]string, len(cols))
	for j, c := range cols {
		headers[j] = tab.result.Columns[c]
		if numeric(tab.result, c) {
			headers[j] = fmt.Sprintf("%*s", widths[j], headers[j])
		}
	}
	padding := strings.Repeat(" ", tab.rowNumberWidth())
	lines := []string{
		padding + grid.Row(headers, widths),
		padding + grid.Separator(widths),
	}
	start, stop := visibleResultRows(tab)
	for index := start; index < stop; index++ {
		selected := tab.resultRow == index
		cells := make([]string, 0, len(cols))
		for _, c := range cols {
			cell := resultCell(tab, tab.result.Rows[index], c)
			style := lipgloss.NewStyle()
			if index%2 == 1 {
				style = style.Background(theme.Current.Panel)
			}
			if selected {
				style = style.Foreground(theme.Current.Accent)
				if c == tab.resultColumn {
					style = style.Reverse(true).Bold(true)
				}
			}
			cells = append(cells, style.Render(cell))
		}
		line := fmt.Sprintf("%s%*d ", marker(selected, " ", "›"), tab.rowNumberWidth()-2, tab.rowNumber(index)) + strings.Join(cells, "  ")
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
	usedLeft := widths[offset]
	for offset > tab.resultLeft && usedLeft+2+widths[offset-1] <= tab.resultWidth-tab.rowNumberWidth() {
		offset--
		usedLeft += 2 + widths[offset]
	}
	available := tab.resultWidth - tab.rowNumberWidth()
	used := 0
	end := offset
	for end < len(widths) && used+widths[end] <= available {
		used += widths[end] + 2
		end++
	}
	// A wider viewport (for example after F4) can reveal earlier columns.
	for end == len(widths) && offset > 0 && used+widths[offset-1] <= available {
		offset--
		used += widths[offset] + 2
	}
	if end == offset {
		end++
	}
	return offset, end
}

func visibleResultRows(tab queryTab) (int, int) {
	viewport := max(1, tab.resultHeight-2)
	start := clamp(tab.resultTop, max(0, tab.resultRow-viewport+1), min(tab.resultRow, max(0, len(tab.result.Rows)-viewport)))
	return start, min(len(tab.result.Rows), start+viewport)
}

func clamp(value, low, high int) int {
	return min(max(value, low), high)
}

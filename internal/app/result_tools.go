package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/ui/grid"
	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type resultTools struct {
	plot       *plotConfig
	source     *bigquery.Result
	indices    []int
	filter     string
	frozen     int
	descending bool
	sortColumn int
}

func (m *model) results() *queryTab {
	t := m.activeQueryTab()
	if len(t.result.Columns) == 0 || len(t.result.Rows) == 0 {
		m.status = "No visible results"
		return nil
	}
	m.focus = focusResults
	m.applyFocus()
	return t
}

func (t *queryTab) rowNumber(i int) uint64 {
	if t.indices != nil {
		i = t.indices[i]
	}
	return t.result.Offset + uint64(i) + 1
}

func nullAt(r bigquery.Row, c int) bool { return c >= len(r.Values) || c < len(r.Null) && r.Null[c] }

func valueAt(r bigquery.Row, c int) string {
	if nullAt(r, c) {
		return "NULL"
	}
	return r.Values[c]
}

func displayValue(r bigquery.Row, c int) string {
	v := valueAt(r, c)
	if v == "" {
		return "''"
	}
	if v == "NULL" && !nullAt(r, c) {
		return "'NULL'"
	}
	return v
}

func numeric(r bigquery.Result, c int) bool {
	if c >= len(r.Types) {
		return false
	}
	switch r.Types[c] {
	case "INTEGER", "INT64", "FLOAT", "FLOAT64", "NUMERIC", "BIGNUMERIC":
		return true
	}
	return false
}

func (m *model) inspectCell() {
	t := m.results()
	if t == nil {
		return
	}
	c := t.resultColumn
	v := displayValue(t.result.Rows[t.resultRow], c)
	var buf bytes.Buffer
	if strings.HasPrefix(v, "{") || strings.HasPrefix(v, "[") {
		if json.Indent(&buf, []byte(v), "", "  ") == nil {
			v = buf.String()
		}
	}
	typ := ""
	if c < len(t.result.Types) {
		typ = t.result.Types[c]
	}
	m.inspector = fmt.Sprintf("Row %d · %s · %s\n\n%s", t.rowNumber(t.resultRow), t.result.Columns[c], typ, v)
	m.infoScroll = 0
}

func (m model) inspectorLines() []string {
	return text.Wrap(strings.ReplaceAll(ansi.Strip(m.inspector), "\t", "  "), max(12, min(90, m.width-10)))
}

func (m model) inspectView() string {
	lines := scrollWindow(m.inspectorLines(), m.infoScroll, max(1, m.height-9))
	return m.centerBox(theme.Title("CELL DETAILS")+"\n\n"+strings.Join(lines, "\n")+"\n\n"+theme.Dim("↑ ↓ scroll    Esc close"), max(12, min(90, m.width-10)))
}

func (m *model) inspectKey(key string) {
	switch key {
	case "esc", "enter", "q":
		m.inspector = ""
	case "up":
		m.infoScroll--
	case "down":
		m.infoScroll++
	case "pgup":
		m.infoScroll -= m.pageStep()
	case "pgdown":
		m.infoScroll += m.pageStep()
	}
	m.infoScroll = clamp(m.infoScroll, 0, max(0, len(m.inspectorLines())-max(1, m.height-9)))
}

func (m *model) freeze() {
	if t := m.results(); t != nil {
		t.resultLeft = 0
		if t.frozen > 0 {
			t.frozen = 0
			m.status = "Columns unfrozen"
		} else {
			t.frozen = t.resultColumn + 1
			m.status = fmt.Sprintf("Frozen through column %d · as space permits", t.frozen)
		}
	}
}

func (t queryTab) displayColumns() ([]int, []int) {
	widths := t.columnWidths
	var cols, sizes []int
	if len(widths) == 0 {
		return nil, nil
	}
	base := 0
	// Keep room for the active cell when the terminal shrinks.
	for base < t.frozen && base < t.resultColumn && widths[base]+widths[t.resultColumn]+2 <= t.resultWidth-t.rowNumberWidth() {
		cols = append(cols, base)
		sizes = append(sizes, widths[base])
		t.resultWidth -= widths[base] + 2
		base++
	}
	t.resultColumn -= base
	t.resultLeft = max(0, t.resultLeft-base)
	first, end := visibleResultColumns(t, widths[base:])
	for i := first + base; i < end+base; i++ {
		cols = append(cols, i)
		sizes = append(sizes, widths[i])
	}
	return cols, sizes
}

func (t *queryTab) applyPageTools() {
	if t.source == nil {
		original := t.result
		t.source = &original
	}
	t.indices = []int{}
	term := strings.ToLower(t.filter)
	for i, row := range t.source.Rows {
		if term == "" {
			t.indices = append(t.indices, i)
			continue
		}
		for c := range t.source.Columns {
			if strings.Contains(strings.ToLower(displayValue(row, c)), term) {
				t.indices = append(t.indices, i)
				break
			}
		}
	}
	if c := t.sortColumn; c >= 0 {
		sort.SliceStable(t.indices, func(i, j int) bool {
			a, b := t.source.Rows[t.indices[i]], t.source.Rows[t.indices[j]]
			if nullAt(a, c) != nullAt(b, c) {
				return nullAt(b, c)
			}
			x, y := valueAt(a, c), valueAt(b, c)
			cmp := strings.Compare(x, y)
			if numeric(t.result, c) {
				n, ok := new(big.Rat).SetString(x)
				k, valid := new(big.Rat).SetString(y)
				if ok && valid {
					cmp = n.Cmp(k)
				}
			}
			if t.descending {
				return cmp > 0
			}
			return cmp < 0
		})
	}
	t.result.Rows = make([]bigquery.Row, len(t.indices))
	for i, index := range t.indices {
		t.result.Rows[i] = t.source.Rows[index]
	}
	t.resultTop, t.resultRow = 0, 0
}

func (m *model) sortPage() {
	t := m.results()
	if t == nil {
		return
	}
	t.descending = t.sortColumn == t.resultColumn && !t.descending
	t.sortColumn = t.resultColumn
	t.applyPageTools()
	m.status = "Sorted current page · " + t.result.Columns[t.sortColumn] + marker(t.descending, " ↑", " ↓")
}

func (m *model) resetPage() {
	t := m.activeQueryTab()
	if t.source != nil {
		t.result = *t.source
	}
	t.source = nil
	t.indices = nil
	t.sortColumn = -1
	t.filter = ""
	t.resultTop = 0
	t.resultRow = 0
	m.status = "Original page order restored"
}

func (m *model) filterPage() {
	t := m.activeQueryTab()
	if len(t.result.Columns) == 0 {
		return
	}
	m.ask("Filter current page · empty to reset", t.filter, func(m *model, s string) tea.Cmd {
		t := m.activeQueryTab()
		t.filter = s
		t.applyPageTools()
		m.focus = focusResults
		m.applyFocus()
		m.status = fmt.Sprintf("%d matches on page", len(t.indices))
		return nil
	})
}

func (m *model) searchPage() {
	if m.results() == nil {
		return
	}
	m.ask("Search cells on current page", "", func(m *model, s string) tea.Cmd {
		t := m.activeQueryTab()
		cols := len(t.result.Columns)
		n := len(t.result.Rows) * cols
		for i := 1; i <= n; i++ {
			k := (t.resultRow*cols + t.resultColumn + i) % n
			if strings.Contains(strings.ToLower(displayValue(t.result.Rows[k/cols], k%cols)), strings.ToLower(s)) {
				t.resultRow, t.resultColumn = k/cols, k%cols
				m.status = "Match on current page"
				return nil
			}
		}
		m.status = "No match on page"
		return nil
	})
}

func resultCell(t queryTab, row bigquery.Row, c int) string {
	v := displayValue(row, c)
	w := t.columnWidths[c]
	if numeric(t.result, c) {
		return fmt.Sprintf("%*s", w, strings.TrimRight(grid.Cell(v, w), " "))
	}
	return grid.Cell(v, w)
}

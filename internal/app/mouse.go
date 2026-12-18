package app

import (
	"image"

	"github.com/0xjrr/bigtui/internal/ui/grid"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const wheelRows = 3

type sideDrag struct {
	panel    focus
	x, width int
}

func (m *model) handleMouse(msg tea.MouseMsg) tea.Cmd {
	if m.viz != nil {
		m.visualMouse(msg)
		return nil
	}
	if d := m.drag; d != nil {
		if msg.Action == tea.MouseActionMotion && msg.Button == tea.MouseButtonLeft || msg.Action == tea.MouseActionRelease {
			delta := msg.X - d.x
			if d.panel == focusHistory {
				delta = -delta
			}
			m.setSideWidth(d.panel, d.width+delta)
			if msg.Action == tea.MouseActionRelease {
				m.drag = nil
			}
			return nil
		}
		m.drag = nil
	}
	point := image.Pt(msg.X, msg.Y)
	if msg.Action != tea.MouseActionPress || !point.In(image.Rect(0, 0, m.width, m.height)) {
		return nil
	}
	delta := 0
	switch msg.Button {
	case tea.MouseButtonLeft:
	case tea.MouseButtonWheelUp:
		delta = -1
	case tea.MouseButtonWheelDown:
		delta = 1
	default:
		return nil
	}
	if m.write.start != nil {
		if delta == 0 {
			_, run, cancel := m.writeView()
			switch {
			case point.In(run):
				m.write.run = true
			case point.In(cancel):
				m.write.run = false
			}
		}
		return nil
	}
	if m.inspector != "" {
		if delta > 0 {
			m.inspectKey("down")
		} else if delta < 0 {
			m.inspectKey("up")
		}
		return nil
	}
	if m.picker.title != "" || m.prompt != "" || m.searchOpen || m.showHelp {
		return nil
	}
	if m.showInfo {
		m.infoMouse(point, delta)
		return nil
	}
	view, bounds := m.workspaceView()
	// Bubble Tea discards the top lines when the terminal is too short.
	point.Y += max(0, lipgloss.Height(view)-m.height)
	if point.In(bounds.popup) {
		return nil
	}
	if delta == 0 {
		// The divider and the full inner border share the same drag target.
		for _, panel := range []focus{focusProjects, focusHistory} {
			box := bounds.panels[panel]
			if box.Empty() || point.Y <= box.Min.Y || point.Y >= box.Max.Y {
				continue
			}
			edge := box.Max.X - 1
			if panel == focusHistory {
				edge = box.Min.X - 1
			}
			if point.X == edge || point.X == edge+1 {
				m.drag = &sideDrag{panel, point.X, box.Dx() - 2}
				if point.In(box) {
					m.focus = panel
					m.applyFocus()
				}
				return nil
			}
		}
	}
	for index, box := range bounds.panels {
		if !point.In(box) {
			continue
		}
		panel := focus(index)
		if delta != 0 {
			switch panel {
			case focusResults:
				return m.scrollResults(delta)
			case focusProjects:
				m.scrollProjects(delta)
			}
			return nil
		}
		m.focus = panel
		m.applyFocus()
		// The title and border take focus without acting on the contents.
		local := point.Sub(box.Min).Sub(image.Pt(1, 2))
		if !local.In(image.Rect(0, 0, box.Dx()-2, box.Dy()-3)) {
			return nil
		}
		switch panel {
		case focusEditor:
			m.activeQueryTab().editor.placeCursor(local.X, local.Y)
		case focusResults:
			m.activeQueryTab().selectCell(local.X, local.Y)
		case focusProjects:
			return m.clickProject(local.Y - 1) // Explorer has one extra row of padding.
		}
		return nil
	}
	return nil
}

func (t *queryTab) selectCell(x, y int) {
	start, stop := visibleResultRows(*t)
	row := start + y - 2 // Header and separator
	if row < start || row >= stop || len(t.columnWidths) == 0 {
		return
	}
	cols, widths := t.displayColumns()
	col := grid.ColumnAt(widths, x-t.rowNumberWidth())
	if col < 0 {
		return
	}
	t.resultTop, t.resultLeft = start, cols[0]
	for _, c := range cols {
		if c >= t.frozen {
			t.resultLeft = c
			break
		}
	}
	t.resultRow, t.resultColumn = row, cols[col]
}

func (m *model) scrollResults(delta int) tea.Cmd {
	t := m.activeQueryTab()
	if t.paging || len(t.result.Rows) == 0 {
		return nil
	}
	start, stop := visibleResultRows(*t)
	if delta < 0 && start == 0 || delta > 0 && stop == len(t.result.Rows) {
		return m.fetchPage(delta, true)
	}
	height := stop - start
	t.resultTop = clamp(start+delta*min(wheelRows, height), 0, len(t.result.Rows)-height)
	t.resultRow = clamp(t.resultRow, t.resultTop, t.resultTop+height-1)
	return nil
}

func (m *model) clickProject(y int) tea.Cmd {
	if y < 0 || y >= m.explorerViewportRows() {
		return nil
	}
	rows := m.projectRows()
	i := m.explorerScrollStart(rows) + y
	if i >= len(rows) || rows[i].project < 0 {
		return nil
	}
	row := rows[i]
	m.active, m.selectedDataset, m.selectedChild = row.project, row.dataset, row.child
	if row.child >= 0 {
		m.recent()
		m.updateProjectScroll()
		return nil
	}
	var expanded bool
	if row.dataset < 0 {
		expanded = row.project < len(m.expanded) && m.expanded[row.project]
	} else {
		expanded = m.datasetExpanded(row.project, row.dataset)
	}
	if expanded {
		m.collapseProject()
		return nil
	}
	return m.expandProject()
}

func (m *model) scrollProjects(delta int) {
	rows := m.projectRows()
	height := m.explorerViewportRows()
	if len(rows) <= height {
		return
	}
	top := clamp(m.explorerScrollStart(rows)+delta*wheelRows, 0, len(rows)-height)
	i := clamp(selectedRowIndex(rows), top, top+height-1)
	// Loading placeholders are never selectable.
	for i >= top && i < top+height && rows[i].project < 0 {
		i += delta
	}
	if i >= top && i < top+height {
		row := rows[i]
		m.active, m.selectedDataset, m.selectedChild = row.project, row.dataset, row.child
		m.projectScroll = top
	}
}

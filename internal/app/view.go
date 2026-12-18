package app

import (
	"fmt"
	"image"
	"strings"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/format"
	"github.com/0xjrr/bigtui/internal/sqlparse"
	"github.com/0xjrr/bigtui/internal/ui/text"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m model) View() string {
	return theme.Canvas(m.screen(), m.width, m.height)
}

func (m model) screen() string {
	switch {
	case m.width == 0:
		return "Starting bigtui..."
	case m.viz != nil:
		return m.visualView()
	case m.picker.title != "":
		return m.pickerView()
	case m.inspector != "":
		return m.inspectView()
	case m.write.start != nil:
		view, _, _ := m.writeView()
		return view
	case m.prompt != "":
		return m.promptView()
	case m.showInfo:
		return m.infoView()
	case m.searchOpen:
		return m.searchView()
	case m.showHelp:
		return m.helpView()
	}
	view, _ := m.workspaceView()
	return view
}

type workspaceBounds struct {
	panels [focusCount]image.Rectangle
	popup  image.Rectangle
}

func boxBounds(x, y int, view string) image.Rectangle {
	width, height := lipgloss.Size(view)
	return image.Rect(x, y, x+width, y+height)
}

func (m model) workspaceView() (string, workspaceBounds) {
	l := m.layout()
	var bounds workspaceBounds
	header := lipgloss.JoinVertical(lipgloss.Left, m.headerView(), m.tabView())
	top := lipgloss.Height(header)
	x := 0
	var parts []string
	if l.explorer {
		explorer := lipgloss.JoinVertical(lipgloss.Left, m.panelTitle(focusProjects), m.projectView())
		bounds.panels[focusProjects] = boxBounds(0, top, explorer)
		x = lipgloss.Width(explorer) + 1
		parts = append(parts, explorer, m.divider(focusProjects, l.sideHeight))
	}
	row, col := 0, 0
	results := m.resultView()
	main := results
	resultTop := top
	if l.editor {
		editor, y, c := m.editorPanel()
		row, col = top+2+y, x+1+c
		bounds.panels[focusEditor] = boxBounds(x, top, editor)
		resultTop += lipgloss.Height(editor)
		main = lipgloss.JoinVertical(lipgloss.Left, editor, main)
	}
	bounds.panels[focusResults] = boxBounds(x, resultTop, results)
	parts = append(parts, main)
	if l.history {
		history := lipgloss.JoinVertical(lipgloss.Left, m.panelTitle(focusHistory), m.historyView())
		bounds.panels[focusHistory] = boxBounds(x+lipgloss.Width(main)+1, top, history)
		parts = append(parts, m.divider(focusHistory, l.sideHeight), history)
	}
	detail, desc := m.contextInfo()
	if desc != "" {
		detail += " · " + desc
	}
	tab := m.activeQueryTab()
	if summary := tab.jobSummary(m.label("f6")); summary != "" && (!m.completionOpen || tab.running()) && m.focus != focusProjects {
		detail = summary
	}
	if theme.Monochrome() {
		switch m.focus {
		case focusEditor:
			e := tab.editor
			a, b := e.selection()
			detail = fmt.Sprintf("Cursor %d · %d selected   %s", e.pos+1, b-a, detail)
		case focusResults:
			if tab.resultColumn < len(tab.result.Columns) {
				detail = "Column " + tab.result.Columns[tab.resultColumn] + "   " + detail
			}
		}
	}
	status := m.status
	if m.storageError != "" {
		status = m.storageError + " · " + status
	}
	if m.sessionError != "" {
		status = m.sessionError + " · " + status
	}
	if m.task.cancel != nil {
		status = m.task.label + " · " + m.label("ctrl+p") + " cancel · " + status
	}
	if v := tab.validation; v != "" && !strings.Contains(status, strings.TrimPrefix(v, "Invalid · ")) {
		status += "   " + v
	}
	if m.vim && m.focus == focusEditor {
		status = marker(m.normal, "INSERT", "NORMAL") + " · " + status
	}
	color := theme.Current.Accent
	if m.sessionError != "" || strings.Contains(status, "failed") || strings.Contains(status, "Invalid") {
		color = theme.Current.Error
	} else if strings.Contains(status, "Valid") || strings.HasPrefix(status, "Returned") {
		color = theme.Current.Literal
	}
	view := lipgloss.JoinVertical(lipgloss.Left, header, lipgloss.JoinHorizontal(lipgloss.Top, parts...), theme.Dim(ansi.Truncate(detail, m.width, "…")), lipgloss.NewStyle().Foreground(color).Render(ansi.Truncate("● "+strings.Join(strings.Fields(status), " "), m.width, "…")), m.shortcutView())
	if l.editor && m.completionOpen && len(m.completionItems) > 0 {
		view, bounds.popup = m.overlayCompletion(view, row, col)
	}
	return view, bounds
}

func (m model) headerView() string {
	title := theme.Strong("BIGTUI") + "  " + theme.Dim("BigQuery workspace")
	switch m.client.(type) {
	case bigquery.OfflineClient, bigquery.DemoClient:
		title = theme.Strong("BIGTUI") + "  " + theme.Emphasis("OFFLINE DEMO")
	}
	billing := "BILLING: none"
	if id := m.billingProjectID(); id != "" {
		billing = "BILLING: " + id
	}
	limit := "Max: default"
	if m.maxBytes > 0 {
		limit = "Max: " + format.Bytes(m.maxBytes)
	}
	if lipgloss.Width(title+"  "+limit+"   "+billing) > m.width {
		title = theme.Strong("BIGTUI")
		if _, ok := m.client.(bigquery.DemoClient); ok {
			title = theme.Emphasis("OFFLINE DEMO")
		}
	}
	billingView := theme.Dim(limit + "   " + billing)
	spacing := max(1, m.width-lipgloss.Width(title)-lipgloss.Width(billingView))
	return title + strings.Repeat(" ", spacing) + billingView
}

func (m model) tabView() string {
	labels := make([]string, len(m.tabs))
	naturalWidth := 0
	for index, tab := range m.tabs {
		title := tab.title
		if !tab.renamed {
			if name := sqlparse.TableTitle(tab.editor.Value()); name != "" {
				title = name
			}
		}
		if theme.Monochrome() && index == m.activeTab && len(m.tabs) > 1 {
			title = "▸ " + title
		}
		if tab.pinned {
			title = "★ " + title
		}
		labels[index] = fmt.Sprintf("%d %s", index+1, strings.Join(strings.Fields(title), " "))
		naturalWidth += lipgloss.Width(labels[index]) + 2
	}
	compressed := naturalWidth > m.width && m.width > 0
	items := make([]string, 0, len(labels))
	for index, label := range labels {
		items = append(items, m.tabLabel(index, label, len(labels), compressed))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, items...)
}

func (m model) tabLabel(index int, label string, count int, compressed bool) string {
	style := lipgloss.NewStyle().Foreground(theme.Current.Muted).Padding(0, 1)
	if index == m.activeTab {
		style = style.Foreground(theme.Current.Ink).Bold(true).Background(theme.Current.Panel).Underline(true)
	}
	if !compressed {
		return style.Render(label)
	}
	width := max(1, m.width/count)
	if index < m.width%count {
		width++
	}
	return style.Width(width).MaxHeight(1).Render(ansi.Truncate(label, max(1, width-2), ""))
}

func (m model) editorView() string {
	v, _, _ := m.editorPanel()
	return v
}
func (m model) editorPanel() (string, int, int) {
	e := m.activeQueryTab().editor
	body, y, x := e.render()
	box := theme.Box(m.focus == focusEditor).Width(e.width).Height(e.height).Render(body)
	return lipgloss.JoinVertical(lipgloss.Left, m.panelTitle(focusEditor), box), y, x
}

func (m model) historyView() string {
	tab := m.tabs[m.activeTab]
	height := m.explorerPanelHeight()
	width := m.historyPanelWidth()
	viewport := height - 2
	// Newest first. Shift the window only when the cursor moves past it.
	end := min(len(tab.history), tab.historyCursor+viewport)
	lines := make([]string, 0, viewport)
	for i := end - 1; i >= max(0, end-viewport); i-- {
		lines = append(lines, historyLine(tab, i, width-2))
	}
	if len(lines) == 0 {
		lines = append(lines, theme.Dim("  No runs yet"))
	}
	return theme.Box(m.focus == focusHistory).Padding(1).Width(width).Height(height).
		Render(strings.Join(lines, "\n"))
}

func historyLine(tab queryTab, index, width int) string {
	record := tab.history[index]
	selected := index == tab.historyCursor
	prefix := fmt.Sprintf("%s%d ", marker(selected, "  ", "▸ "), index+1)
	suffix := " [" + record.status + "]"
	query := strings.Join(strings.Fields(record.sql), " ")
	available := width - lipgloss.Width(prefix+suffix)
	line := prefix + ansi.Truncate(query, max(1, available), "…") + suffix
	if selected {
		return theme.Selected(line)
	}
	return line
}

func (m model) contextInfoView() string {
	name, detail := m.contextInfo()
	width := max(8, m.width-2)
	style := lipgloss.NewStyle().Foreground(theme.Current.Ink).Width(width).Height(2)
	if name == "" {
		return style.Render("")
	}
	lines := text.Wrap(name, width)
	if detail != "" {
		lines = append(lines, text.Wrap(detail, width)...)
	}
	lines = lines[:min(len(lines), 2)]
	for len(lines) < 2 {
		lines = append(lines, "")
	}
	return style.Render(strings.Join(lines, "\n"))
}

func (m model) contextInfo() (string, string) {
	if m.focus == focusEditor && m.completionOpen && len(m.completionItems) > 0 {
		item := m.completionItems[m.completionCursor]
		return item.Label, item.Detail
	}
	if len(m.projects) == 0 || m.active < 0 || m.active >= len(m.projects) {
		return "", ""
	}
	name := m.projects[m.active].ID
	if !m.datasetExists(m.active, m.selectedDataset) {
		return name, ""
	}
	dataset := m.projects[m.active].Resources[m.selectedDataset]
	name += "." + dataset.Name
	if m.selectedChild >= 0 && m.selectedChild < len(dataset.Children) {
		name += "." + dataset.Children[m.selectedChild].Name
	}
	return name, ""
}

func (m model) divider(panel focus, height int) string {
	style := lipgloss.NewStyle().Foreground(theme.Current.Border).Faint(true)
	if m.drag != nil && m.drag.panel == panel {
		style = style.Foreground(theme.Current.Accent).Faint(false)
	}
	line := style.Render("│")
	// Leave the rounded top and bottom corners clear.
	return "\n" + strings.Repeat("\n"+line, height)
}

func (m model) shortcutView() string {
	if m.drag != nil {
		width := m.projectPanelWidth()
		if m.drag.panel == focusHistory {
			width = m.historyPanelWidth()
		}
		return theme.Emphasis(fmt.Sprintf("%s   %d columns   ·   Drag to resize", focusLabel(m.drag.panel), width))
	}
	keys := map[focus][]string{focusEditor: {"f5", "f8", "ctrl+r", "ctrl+f"}, focusProjects: {"alt+e", "ctrl+s", "alt+v"}, focusResults: {"alt+a", "alt+i", "f4"}, focusHistory: {"alt+h"}}
	if m.focus == focusEditor && len(m.activeQueryTab().result.Rows) > 0 {
		keys[focusEditor] = append([]string{"alt+a"}, keys[focusEditor]...)
	}
	hint := m.actionHints(append([]string{"ctrl+p"}, keys[m.focus]...)...)
	if m.focus == focusProjects || m.focus == focusHistory {
		hint = "Drag or Alt+-/= resize   " + hint
	}
	return theme.Bright(ansi.Truncate(hint+"   F1 Help   Tab Focus   "+m.label("ctrl+n")+" New tab", m.width, "…"))
}

func focusLabel(current focus) string {
	switch current {
	case focusProjects:
		return "EXPLORER"
	case focusEditor:
		return "QUERY EDITOR"
	case focusResults:
		return "RESULTS"
	case focusHistory:
		return "RUN HISTORY"

	default:
		return "UNKNOWN"
	}
}

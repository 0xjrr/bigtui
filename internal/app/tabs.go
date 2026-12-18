package app

import (
	"time"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/naming"
)

func newQueryTab(title, sql string) queryTab {
	editor := editor{width: 72, height: 7}
	editor.SetValue(sql)
	return queryTab{title: title, editor: editor}
}

func (m *model) addTab() {
	title := naming.RandomCity()
	m.tabs = append(m.tabs, newQueryTab(title, ""))
	m.activeTab = len(m.tabs) - 1
	m.lastTabID++
	m.activeQueryTab().id = m.lastTabID
	m.resizeTab(m.activeTab)
	m.applyFocus()
	m.status = "Opened " + title
}

func (m *model) closeTab() {
	if m.activeQueryTab().pinned {
		m.status = "Unpin this tab before closing"
		return
	}
	if len(m.tabs) == 1 {
		m.status = "Cannot close the last tab."
		return
	}
	if _, ok := m.client.(bigquery.Runner); ok && m.activeQueryTab().running() {
		m.status = "Running job · use " + m.label("f6") + " before closing this tab"
		return
	}
	t := m.activeQueryTab()
	m.closed = append(m.closed, closedQuery{t.title, t.editor.value, t.path, t.renamed})
	if len(m.closed) > 20 {
		m.closed = m.closed[len(m.closed)-20:]
	}
	m.activeQueryTab().invalidateAnalysis()
	closed := m.tabs[m.activeTab].title
	copy(m.tabs[m.activeTab:], m.tabs[m.activeTab+1:])
	m.tabs[len(m.tabs)-1] = queryTab{}
	m.tabs = m.tabs[:len(m.tabs)-1]
	m.activeTab = min(m.activeTab, len(m.tabs)-1)
	m.applyFocus()
	m.status = "Closed " + closed
}

func (m *model) switchTab(direction int) {
	if len(m.tabs) < 2 {
		return
	}
	m.activeTab = (m.activeTab + direction + len(m.tabs)) % len(m.tabs)
	m.applyFocus()
	m.status = "Switched to " + m.tabs[m.activeTab].title
}

func (m *model) resizeTab(index int) {
	if index < 0 || index >= len(m.tabs) {
		return
	}
	l := m.layout()
	tab := &m.tabs[index]
	tab.editor.hideNumbers, tab.editor.plain = !m.settings.LineNumbers, !m.settings.Highlight
	tab.editor.width = l.width
	tab.editor.height = l.editorHeight
	tab.resultWidth, tab.resultHeight = l.width, l.resultHeight
}

func (m model) tabIndex(id int) int {
	for i := range m.tabs {
		if m.tabs[i].id == id {
			return i
		}
	}
	return -1
}

func (m *model) recordQuery() int {
	tab := m.activeQueryTab()
	tab.history = append(tab.history, runRecord{sql: tab.editor.Value(), started: time.Now(), status: "running"})
	tab.historyCursor = len(tab.history) - 1
	return tab.historyCursor
}

func (m *model) moveHistoryCursor(direction int) {
	tab := m.activeQueryTab()
	if direction > 0 && tab.historyCursor > 0 {
		tab.historyCursor--
		return
	}
	if direction < 0 && tab.historyCursor < len(tab.history)-1 {
		tab.historyCursor++
	}
}

func (m *model) loadHistoryQuery() {
	tab := m.activeQueryTab()
	if len(tab.history) == 0 {
		return
	}
	tab.editor.SetValue(tab.history[tab.historyCursor].sql)
	m.focus = focusEditor
	m.applyFocus()
	m.status = "Loaded query from run history"
}

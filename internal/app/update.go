package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/format"
	"github.com/0xjrr/bigtui/internal/ui/text"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	project := m.billingProjectID()
	oldID, oldSQL := m.activeQueryTab().id, m.activeQueryTab().editor.value
	cmd := m.update(msg)
	if m.recovery != nil {
		cmd = tea.Batch(cmd, m.scheduleSave())
	}
	if _, ok := m.client.(bigquery.Analyzer); !ok {
		return m, cmd
	}
	if project != m.billingProjectID() {
		for i := range m.tabs {
			m.tabs[i].invalidateAnalysis()
		}
	}
	// Include paste, completions, history and Explorer inserts. A cursor
	// movement or blink with unchanged SQL must not trigger a dry run.
	tab := m.activeQueryTab()
	if tab.id == oldID && oldSQL != tab.editor.value {
		tab.deferEstimate = false
	}
	if !tab.deferEstimate && m.billingProjectID() != "" && tab.analysisSQL != tab.editor.Value() {
		cmd = tea.Batch(cmd, m.analyzeQuery())
	}
	return m, cmd
}

func (m *model) update(msg tea.Msg) tea.Cmd {
	switch message := msg.(type) {
	case saveDrafts:
		m.checkpointSession()
		return nil
	case columnsLoaded:
		if m.schemas == nil {
			return nil
		}
		if message.err != nil {
			delete(m.schemas, message.path)
			m.status = "Column lookup failed · " + message.err.Error()
			return nil
		}
		m.schemas[message.path] = message.cols
		t := m.activeQueryTab()
		if t.id == message.tabID && t.editor.value == message.sql && t.editor.pos == message.cursor && m.focus == focusEditor && m.picker.title == "" && m.prompt == "" {
			return m.refreshCompletion()
		}
		return nil
	case taskDone:
		m.finishTask(message)
		return nil
	case clipboardResult:
		m.status = string(message)
		return nil
	case tea.WindowSizeMsg:
		m.resize(message.Width, message.Height)
	case tea.MouseMsg:
		return m.handleMouse(message)
	case jobReady:
		return m.startWait(message)
	case cancelResult:
		i := m.tabIndex(message.tabID)
		if i >= 0 && m.tabs[i].running() && len(m.tabs[i].history)-1 == message.history && message.err != nil {
			m.tabs[i].cancelling = false
			if i == m.activeTab {
				m.status = "Cancellation failed: " + message.err.Error()
			}
		}
		return nil
	case elapsed:
		i := m.tabIndex(message.tabID)
		if i >= 0 && m.tabs[i].running() && len(m.tabs[i].history)-1 == message.history {
			return tick(message)
		}
		return nil
	case pageResult:
		m.applyPage(message)
		return nil
	case queryFinished:
		m.applyQueryResult(message)
		return nil
	case queryAnalyzed:
		m.applyAnalysis(message)
	case projectsLoaded:
		if m.applyProjects(message) {
			return nil
		}
	case datasetsLoaded:
		if command, stop := m.applyDatasets(message); stop {
			return command
		}
	case tablesLoaded:
		if command, stop := m.applyTables(message); stop {
			return command
		}
	case resourceLoaded:
		if m.applyResource(message) {
			return nil
		}
	case tea.KeyMsg:
		m.drag = nil
		if command, stop := m.handleKey(message); stop {
			return command
		}
	}
	return m.forwardToFocus(msg)
}

func (m *model) forwardToFocus(msg tea.Msg) tea.Cmd {
	tab := m.activeQueryTab()
	var command tea.Cmd
	switch m.focus {
	case focusEditor:
		tab.editor, command = tab.editor.Update(msg)
		if _, ok := msg.(tea.KeyMsg); !ok {
			return command
		}
		if m.vim && m.normal {
			m.closeCompletion()
			return command
		}
		if a, b := tab.editor.selection(); a != b || len(tab.editor.cursors) > 0 {
			m.closeCompletion()
			return command
		}
		return tea.Batch(command, m.refreshCompletion())
	}
	return command
}

func (m *model) resize(width, height int) {
	m.drag = nil
	m.width, m.height = width, height
	if width >= 100 {
		m.compactPanel = nil
	}
	m.searchInput.Width = max(1, width-12)
	if !m.layout().visible(m.focus) {
		m.focus = focusEditor
		if m.maximized {
			m.focus = focusResults
		}
		m.applyFocus()
	}
	for index := range m.tabs {
		m.resizeTab(index)
	}
	m.updateProjectScroll()
}

func (m *model) applyQueryResult(msg queryFinished) {
	i := m.tabIndex(msg.tabID)
	if i < 0 {
		return
	}
	tab := &m.tabs[i]
	// History is append-only, so the index identifies a run within its tab.
	if msg.history < 0 || msg.history >= len(tab.history) {
		return
	}
	record := &tab.history[msg.history]
	if record.status != "running" {
		return
	}
	record.stats = msg.stats
	record.duration = msg.stats.Duration
	if record.duration <= 0 {
		record.duration = time.Since(record.started)
	}
	switch {
	case errors.Is(msg.err, context.Canceled):
		record.status = "cancelled"
	case errors.Is(msg.err, context.DeadlineExceeded):
		record.status = "timed out"
	case msg.err != nil:
		record.status = "failed"
	default:
		record.status = "done"
		record.rows = msg.result.Total
	}
	m.remember(tab, *record)
	if msg.history != len(tab.history)-1 {
		return
	}
	tab.cancelling = false
	tab.firstPageFailed = msg.pageErr != nil
	if msg.err == nil {
		m.setResult(i, msg.result)
	}
	if i != m.activeTab {
		return
	}
	if tab.firstPageFailed {
		m.status = "Job completed · result read failed: " + msg.pageErr.Error()
		return
	}
	switch record.status {
	case "cancelled":
		m.status = "Query cancelled"
	case "timed out":
		m.status = "Timed out · check job status before retrying"
	case "failed":
		m.status = "Query failed: " + tab.locateError(*record, msg.err)
	default:
		if msg.result.Total == 1 {
			m.status = "Returned 1 row"
		} else {
			m.status = fmt.Sprintf("Returned %d rows", msg.result.Total)
		}
	}
}

func (m *model) applyAnalysis(msg queryAnalyzed) {
	i := m.tabIndex(msg.tabID)
	if i < 0 || m.tabs[i].revision != msg.revision {
		return
	}
	tab := &m.tabs[i]
	tab.cancelAnalysis = nil
	if msg.analysis.Err != nil {
		tab.validation = "Invalid · " + text.Truncate(format.ValidationError(msg.analysis.Err), 70)
		return
	}
	if !msg.analysis.Valid {
		return
	}
	tab.validation = fmt.Sprintf("Script estimate · %s", format.Bytes(msg.analysis.BytesProcessed))
}

func (m *model) applyProjects(msg projectsLoaded) bool {
	if msg.err != nil {
		m.status = "Project loading failed: " + msg.err.Error()
		return true
	}
	m.projects = msg.projects
	m.expanded = make([]bool, len(msg.projects))
	m.billingProject = 0
	m.selectedDataset = -1
	m.selectedChild = -1
	m.projectLoading = map[int]bool{}
	m.datasetLoading = map[string]bool{}
	m.datasetsLoaded = map[int]bool{}
	m.tablesLoaded = map[string]bool{}
	m.projectScroll = 0
	m.updateProjectScroll()
	m.status = fmt.Sprintf("Ready. Loaded %d projects.", len(msg.projects))
	m.chooseProject()
	return false
}

func (m *model) applyDatasets(msg datasetsLoaded) (tea.Cmd, bool) {
	if msg.includeHidden != m.showHiddenDatasets {
		return nil, true
	}
	m.projectLoading[msg.projectIndex] = false
	if msg.err != nil {
		m.status = "Dataset loading failed: " + msg.err.Error()
		return nil, true
	}
	if msg.projectIndex < 0 || msg.projectIndex >= len(m.projects) {
		return nil, false
	}
	m.projects[msg.projectIndex].Resources = msg.resources
	m.datasetsLoaded[msg.projectIndex] = true
	m.updateProjectScroll()
	m.status = fmt.Sprintf("Loaded %d datasets.", len(msg.resources))
	if m.focus != focusEditor {
		return nil, false
	}
	return m.refreshCompletion(), true
}

func (m *model) applyTables(msg tablesLoaded) (tea.Cmd, bool) {
	key := datasetKey(msg.projectIndex, msg.datasetIndex)
	m.datasetLoading[key] = false
	if msg.err != nil {
		m.status = "Table loading failed: " + msg.err.Error()
		return nil, true
	}
	if !m.datasetExists(msg.projectIndex, msg.datasetIndex) {
		return nil, false
	}
	dataset := &m.projects[msg.projectIndex].Resources[msg.datasetIndex]
	dataset.Children = msg.resources
	dataset.ChildrenLoaded = true
	m.tablesLoaded[key] = true
	m.updateProjectScroll()
	m.status = fmt.Sprintf("Loaded %d tables/views.", len(msg.resources))
	if m.focus != focusEditor {
		return nil, false
	}
	return m.refreshCompletion(), true
}

func (m *model) applyResource(msg resourceLoaded) bool {
	m.resourceLoading = false
	if msg.err != nil {
		m.status = "Resource details failed: " + msg.err.Error()
		return true
	}
	if !m.datasetExists(msg.projectIndex, msg.datasetIndex) {
		return false
	}
	dataset := &m.projects[msg.projectIndex].Resources[msg.datasetIndex]
	if msg.childIndex < 0 || msg.childIndex >= len(dataset.Children) {
		return false
	}
	delete(m.schemas, m.projects[msg.projectIndex].ID+"."+dataset.Name+"."+msg.resource.Name)
	dataset.Children[msg.childIndex] = msg.resource
	m.status = "Loaded details for " + msg.resource.Name
	return false
}

func (m model) datasetExists(projectIndex, datasetIndex int) bool {
	if projectIndex < 0 || projectIndex >= len(m.projects) {
		return false
	}
	return datasetIndex >= 0 && datasetIndex < len(m.projects[projectIndex].Resources)
}

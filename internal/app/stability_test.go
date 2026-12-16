package app

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestOfflineResultReplacementResetsSelection(t *testing.T) {
	m := initialModelWithProjects(bigquery.OfflineClient{}, project.MockProjects())
	m.resize(80, 24)
	for _, sql := range []string{"SELECT * FROM customers", "SELECT 1;", "SELECT * FROM customers"} {
		m.activeQueryTab().editor.SetValue(sql)
		var cmd tea.Cmd
		m, cmd = press(m, tea.KeyCtrlR)
		m = runCommand(t, m, cmd)
		tab := m.activeQueryTab()
		if tab.resultRow != 0 || tab.resultColumn != 0 {
			t.Fatal("old result cursor survived replacement")
		}
		want := "customer_id"
		if sql == "SELECT 1;" {
			want = "value"
		}
		if !strings.Contains(m.renderResults(), want) {
			t.Fatalf("missing %s in %q", want, m.renderResults())
		}
		m.moveResultRow(4)
		m.moveResultColumn(4)
	}
}

func TestClosingTabDoesNotRedirectPendingQueries(t *testing.T) {
	m := initialModelWithProjects(bigquery.OfflineClient{}, project.MockProjects())
	m.activeQueryTab().editor.SetValue("SELECT * FROM customers")
	m, first := press(m, tea.KeyCtrlR)
	m.addTab()
	m.activeQueryTab().editor.SetValue("SELECT 1")
	m, second := press(m, tea.KeyCtrlR)
	m.switchTab(-1)
	m.closeTab()
	m = runCommand(t, m, first)
	if m.tabs[0].history[0].status != "running" || m.tabs[0].result.Total != 0 {
		t.Fatal("closed tab modified another tab")
	}
	m = runCommand(t, m, second)
	if m.tabs[0].history[0].status != "done" || m.tabs[0].result.Total != 1 {
		t.Fatal("query lost when its tab moved")
	}
}

func TestLatestQueryOwnsResultsAndBackgroundRunsKeepHistory(t *testing.T) {
	m := initialModelWithProjects(bigquery.OfflineClient{}, project.MockProjects())
	m.activeQueryTab().editor.SetValue("SELECT * FROM customers")
	m, first := press(m, tea.KeyCtrlR)
	m.activeQueryTab().editor.SetValue("SELECT 1")
	// Simulate an already queued run independently of the duplicate submission guard.
	second := m.runQuery(m.recordQuery())
	m.addTab()
	status := m.status
	m = runCommand(t, m, second)
	m = runCommand(t, m, first)
	if m.status != status || m.tabs[0].result.Total != 1 || m.tabs[0].history[0].rows != 5 || m.tabs[0].history[1].rows != 1 {
		t.Fatal("out-of-order responses corrupted results, history or status")
	}
}

func TestAnalysisInvalidation(t *testing.T) {
	m := initialModelWithProjects(analyzerClient{clientFunc: stubClient()}, project.MockProjects())
	m.activeQueryTab().editor.SetValue("SELECT 1")
	obsolete := m.analyzeQuery()
	old := queryAnalyzed{revision: m.activeQueryTab().revision, analysis: bigquery.Analysis{Valid: true}}
	m, _ = press(m, tea.KeyLeft)
	if m.activeQueryTab().revision != old.revision {
		t.Fatal("cursor movement scheduled another dry run")
	}
	m, _ = typeRunes(m, '2')
	if obsolete() != nil {
		t.Fatal("cancelled debounce still invoked the analyzer")
	}
	m, _ = send(m, old)
	if m.activeQueryTab().validation != "" {
		t.Fatal("accepted stale SQL validation")
	}
	current := old
	current.revision = m.activeQueryTab().revision
	m.addTab()
	m, _ = send(m, current)
	if m.tabs[0].validation == "" || m.activeQueryTab().validation != "" {
		t.Fatal("validation crossed tabs")
	}
	m.focus = focusProjects
	m.active = 1
	m, _ = press(m, tea.KeyCtrlB)
	m, _ = send(m, current)
	if m.tabs[0].validation != "" {
		t.Fatal("old billing project's estimate reappeared")
	}
}

func TestWorkspaceBoundsAcrossFocusAndHistory(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			m := newMockModel()
			m.resize(size[0], size[1])
			check := func(label string) {
				t.Helper()
				v := m.View()
				if lipgloss.Width(v) > m.width || lipgloss.Height(v) > m.height || !utf8.ValidString(v) {
					t.Errorf("%s rendered %d×%d, valid UTF-8 %t", label, lipgloss.Width(v), lipgloss.Height(v), utf8.ValidString(v))
				}
			}
			check("empty")
			m.expanded[0] = true
			m.projectLoading[0] = true
			m.expandedDataset[datasetKey(0, 0)] = true
			m.datasetLoading[datasetKey(0, 0)] = true
			check("expanded and loading")
			m.setResult(0, bigqueryResult())
			m.activeQueryTab().editor.SetValue("SELECT '東京 🏙️' FROM customers")
			for i := 0; i < 60; i++ {
				m.recordQuery()
			}
			m.status = strings.Repeat("長いエラー\n", 40)
			for f := focusProjects; f < focusCount; f++ {
				m.focus = f
				m.applyFocus()
				check(focusLabel(f))
			}
			if !strings.Contains(m.historyView(), "▸ 60 ") {
				t.Fatal("newest run not visible")
			}
			for i := 0; i < 60; i++ {
				m.moveHistoryCursor(1)
			}
			if !strings.Contains(m.historyView(), "▸ 1 ") {
				t.Fatal("oldest run not visible")
			}
			check("oldest run")
			m.openSearch()
			check("search")
			m, _ = typeRunes(m, []rune(strings.Repeat("界", 60))...)
			check("long search")
		})
	}
}

func TestRunDismissesSuggestionsBeforeNavigatingResults(t *testing.T) {
	m := newMockModel()
	m, _ = typeRunes(m, []rune("SELECT * FROM customers")...)
	if !m.completionOpen {
		t.Fatal("expected a suggested table")
	}
	m, _ = press(m, tea.KeyCtrlR)
	m, _ = press(m, tea.KeyTab)
	if m.focus != focusResults {
		t.Fatal("Tab accepted a stale suggestion after running")
	}
}

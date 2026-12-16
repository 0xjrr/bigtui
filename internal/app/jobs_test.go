package app

import (
	"context"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func demoModel(sql string) model {
	m := initialModelWithProjects(bigquery.DemoClient{}, project.MockProjects())
	m.resize(140, 40)
	m.activeQueryTab().editor.SetValue(sql)
	return m
}

func finishDemo(m *model, cmd tea.Cmd) {
	msg := cmd()
	if ready, ok := msg.(jobReady); ok {
		batch := m.startWait(ready)().(tea.BatchMsg)
		msg = batch[0]()
	}
	m.update(msg)
}

func TestRunScope(t *testing.T) {
	m := demoModel("SELECT 'é;';\nSELECT 1;")
	tab := m.activeQueryTab()
	key := func(k tea.KeyType) tea.Cmd { return m.update(tea.KeyMsg{Type: k}) }
	if key(tea.KeyF8) != nil || len(tab.history) != 0 {
		t.Fatal("empty selection ran")
	}
	finishDemo(&m, key(tea.KeyF5))
	if r := tab.history[0]; r.sql != "SELECT 1;" || r.mode != "statement" || !r.stats.CacheHit || r.rows != 1 || r.duration <= 0 || r.jobID == "" {
		t.Fatalf("statement %+v", r)
	}
	key(tea.KeyShiftHome)
	finishDemo(&m, key(tea.KeyF8))
	if r := tab.history[1]; r.sql != "SELECT 1;" || r.mode != "selection" || r.line != 2 {
		t.Fatalf("selection %+v", r)
	}
	finishDemo(&m, key(tea.KeyCtrlR))
	if r := tab.history[2]; r.sql != tab.editor.value || r.mode != "script" {
		t.Fatalf("script %+v", r)
	}
}

func TestSelectionErrorLocation(t *testing.T) {
	m := demoModel("SELECT 1;\né  error")
	tab := m.activeQueryTab()
	for i := 0; i < 5; i++ {
		m.update(tea.KeyMsg{Type: tea.KeyShiftLeft})
	}
	finishDemo(&m, m.execute("selection"))
	if tab.editor.pos != 13 || tab.editor.selecting || !strings.Contains(m.status, "line 2, column 4") {
		t.Fatalf("%d %s", tab.editor.pos, m.status)
	}
}

func TestCancellationBeforeAndAfterSubmission(t *testing.T) {
	for _, early := range []bool{false, true} {
		m := demoModel("slow")
		tab := m.activeQueryTab()
		start := m.execute("script")
		if m.execute("script") != nil || len(tab.history) != 1 {
			t.Fatal("duplicate submission")
		}
		if early && m.cancelRun() != nil {
			t.Fatal("job ID still pending")
		}
		ready := start().(jobReady)
		batch := m.startWait(ready)().(tea.BatchMsg)
		var cancel tea.Cmd
		if early {
			cancel = batch[1]
		} else {
			cancel = m.cancelRun()
		}
		m.update(cancel())
		if !tab.running() || !tab.cancelling || m.cancelRun() != nil {
			t.Fatal("acknowledgment is not a terminal status")
		}
		m.update(batch[0]())
		if tab.history[0].status != "cancelled" || tab.cancelling || m.update(elapsed{tab.id, 0}) != nil {
			t.Fatal(m.status)
		}
		m.update(queryFinished{tabID: tab.id, history: 0})
		if tab.history[0].status != "cancelled" {
			t.Fatal("late completion changed cancellation")
		}
		m.execute("script")
		m.update(queryFinished{tabID: tab.id, history: 1, err: context.DeadlineExceeded})
		if tab.history[1].status != "timed out" {
			t.Fatal(m.status)
		}
	}
}

func TestConfirmationAndLimit(t *testing.T) {
	m := demoModel("DELETE FROM t WHERE true")
	tab := m.activeQueryTab()
	if m.execute("script") != nil || !strings.Contains(m.prompt, m.billingProjectID()) {
		t.Fatal(m.prompt)
	}
	m.promptKey(tea.KeyMsg{Type: tea.KeyEsc})
	if len(tab.history) != 0 {
		t.Fatal("submitted after escape")
	}
	m.execute("script")
	m.input.SetValue("RUN")
	finishDemo(&m, m.promptKey(tea.KeyMsg{Type: tea.KeyEnter}))
	if len(tab.history) != 1 || tab.history[0].status != "done" {
		t.Fatal(m.status)
	}
	tab.editor.SetValue("large")
	for _, v := range []string{"1000000000", "-1", "invalid"} {
		m.editLimit()
		m.input.SetValue(v)
		m.promptKey(tea.KeyMsg{Type: tea.KeyEnter})
		if m.maxBytes != 1000000000 {
			t.Fatal("invalid billing limit")
		}
	}
	m.update(m.analyzeQuery()())
	if !strings.Contains(tab.validation, "exceeds limit") {
		t.Fatal(tab.validation)
	}
	finishDemo(&m, m.execute("script"))
	if !strings.Contains(m.status, "exceeds limit") || tab.history[1].jobID != "" || len(tab.result.Rows) > 0 {
		t.Fatal(m.status)
	}
}

func TestBoundedPages(t *testing.T) {
	m := demoModel("pages;")
	m.pageSize = 100
	finishDemo(&m, m.execute("script"))
	tab := m.activeQueryTab()
	if m.page(-1) != nil {
		t.Fatal("before first page")
	}
	for i := 1; i <= 10; i++ {
		cmd := m.page(1)
		if m.page(1) != nil {
			t.Fatal("concurrent page read")
		}
		m.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
		m.update(cmd())
		if tab.result.Offset != uint64(100*i) || len(tab.result.Rows) > 100 || len(tab.columnWidths) != len(tab.result.Columns) {
			t.Fatalf("page %d", i)
		}
	}
	if m.page(1) != nil || len(tab.result.Rows) != 25 || tab.result.Total != 1025 || !strings.HasSuffix(tab.editor.value, "!!!!!!!!!!") {
		t.Fatal("last page")
	}
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
		m.resize(size[0], size[1])
		view := m.View()
		if !strings.Contains(view, "1001–1025 of 1025") || lipgloss.Width(view) > size[0] || lipgloss.Height(view) > size[1] {
			t.Fatalf("view %v\n%s", size, view)
		}
		lines := strings.Split(m.renderResults(), "\n")
		if !strings.Contains(lines[2], "1001") || strings.Index(lines[0], "customer_id") != strings.LastIndex(strings.Replace(lines[2], "›", " ", 1), "1001") {
			t.Fatalf("alignment %q", lines[2])
		}
	}
	m.update(m.page(-1)())
	if tab.result.Offset != 900 || len(tab.result.Rows) != 100 || tab.result.Rows[0].Values[0] != "901" {
		t.Fatal("previous page")
	}
}

func TestFirstPageFailureRetriesOnlyTheRead(t *testing.T) {
	m := demoModel("pages")
	ready := m.execute("script")().(jobReady)
	batch := m.startWait(ready)().(tea.BatchMsg)
	msg := batch[0]().(queryFinished)
	msg.result = bigquery.Result{}
	msg.pageErr = context.DeadlineExceeded
	m.update(msg)
	tab := m.activeQueryTab()
	if tab.history[0].status != "done" || !strings.Contains(m.renderResults(), "retry") {
		t.Fatal(m.status)
	}
	m.update(m.page(1)())
	if tab.firstPageFailed || tab.result.Total != 1025 || tab.result.Offset != 0 || len(tab.history) != 1 || tab.history[0].jobID != ready.job.ID() {
		t.Fatal("failed to retrieve original results")
	}
}

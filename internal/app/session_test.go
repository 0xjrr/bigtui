package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
)

func sessionModel(o Options) model {
	m := initialModelWithProjects(analyzerClient{clientFunc: stubClient()}, project.MockProjects())
	m.configure(o)
	return m
}

func TestSessionRecovery(t *testing.T) {
	dir := profile(t)
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "secret-credentials")
	o := DefaultOptions()
	o.Restore = true
	m := sessionModel(o)
	m.resize(160, 50)
	m.edit().SetValue("SELECT '東京'")
	m.tabs[0].editor.pos = 9
	m.pinTab()
	m.tabs[0].path = "/secret-file-path"
	m.tabs[0].history = []runRecord{{sql: "secret-history", jobID: "secret-job"}}
	m.setResult(0, bigqueryResult())
	m.addTab()
	m.edit().SetValue("DELETE FROM t WHERE id=2")
	m.edit().pos = 5
	m.leftWidth, m.rightWidth = 38, 24
	m.togglePanel(focusHistory)
	if cmd := m.scheduleSave(); cmd == nil || m.scheduleSave() != nil {
		t.Fatal("expected a single pending checkpoint")
	}
	m.update(saveDrafts{})
	path := filepath.Join(dir, "session.json")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "secret") || strings.Contains(string(data), "Ada Lovelace") {
		t.Fatal("unexpected session contents", err)
	}
	m = sessionModel(o)
	if len(m.tabs) != 2 || m.activeTab != 1 || !m.tabs[0].pinned || m.tabs[0].editor.pos != 9 || m.tabs[1].editor.pos != 5 || m.tabs[0].editor.value != "SELECT '東京'" || !strings.HasPrefix(m.tabs[1].editor.value, "DELETE") || m.leftWidth != 38 || m.rightWidth != 24 || m.rightMode != -1 {
		t.Fatal(m.snapshot(), m.sessionError)
	}
	if m.Init() != nil {
		t.Fatal("unexpected startup work")
	}
	m, cmd := send(m, tea.WindowSizeMsg{Width: 100, Height: 30})
	if cmd != nil || m.layout().history || m.projectPanelWidth() != 33 {
		t.Fatal("resize estimated SQL or lost layout")
	}
	m.resize(160, 50)
	if m.projectPanelWidth() != 38 {
		t.Fatal("lost preferred width")
	}
	m, _ = press(m, tea.KeyCtrlLeft)
	for _, tab := range m.tabs {
		if !tab.deferEstimate || tab.cancelAnalysis != nil || len(tab.history) != 0 || len(tab.result.Rows) != 0 {
			t.Fatal("restored a job or scheduled an estimate")
		}
	}
	m, _ = typeRunes(m, '!')
	if m.tabs[0].deferEstimate || m.tabs[0].cancelAnalysis == nil {
		t.Fatal("edits should reenable validation")
	}
	m.tabs[0].invalidateAnalysis()
	m, cmd = press(m, tea.KeyCtrlC)
	if cmd == nil {
		t.Fatal("missing quit")
	}
	o.SQLFile, o.SQL = "extra.sql", "SELECT 2"
	reopened := sessionModel(o)
	if len(reopened.tabs) != 3 || reopened.activeTab != 2 || reopened.tabs[0].editor.value != m.tabs[0].editor.value || reopened.tabs[2].editor.value != o.SQL {
		t.Fatal("quit did not flush drafts or --file replaced a draft")
	}
}

func TestSessionInterruptedWriteAndInvalidFiles(t *testing.T) {
	dir := profile(t)
	opts := DefaultOptions()
	opts.Restore = true
	m := sessionModel(opts)
	m.edit().SetValue("draft")
	if err := m.saveSession(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "session.json")
	err := writeFile(path, true, func(w io.Writer) error {
		_, _ = io.WriteString(w, "partial")
		return errors.New("interrupted")
	})
	if err == nil {
		t.Fatal("interruption ignored")
	}
	if recovered := sessionModel(opts); recovered.tabs[0].editor.value != "draft" {
		t.Fatal("lost last checkpoint")
	}
	for _, text := range []string{"{", "null", `{"Version":1,"Tabs":[{"Cursor":-1}]}`, `{"Version":1,"Tabs":[{}],"Layout":{"Focus":27}}`} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		r := sessionModel(opts)
		if r.recovery != nil || r.sessionError == "" {
			t.Fatal("invalid recovery accepted")
		}
		r.update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if data, _ := os.ReadFile(path); string(data) != text {
			t.Fatal("damaged session overwritten")
		}
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if r := sessionModel(opts); !strings.Contains(r.sessionError, "private file") {
		t.Fatal(r.sessionError)
	}
}

func TestSessionConcurrentChange(t *testing.T) {
	profile(t)
	opts := DefaultOptions()
	opts.Restore = true
	first := sessionModel(opts)
	if err := first.saveSession(); err != nil {
		t.Fatal(err)
	}
	second := sessionModel(opts)
	first.edit().SetValue("first")
	if err := first.saveSession(); err != nil {
		t.Fatal(err)
	}
	second.edit().SetValue("second")
	if second.checkpointSession() || second.sessionError == "" {
		t.Fatal("overwrote a newer draft")
	}
	if r := sessionModel(opts); r.tabs[0].editor.value != "first" {
		t.Fatal("lost first draft")
	}
}

func TestSessionOptInAndMockIsolation(t *testing.T) {
	dir := profile(t)
	o := DefaultOptions()
	m := sessionModel(o)
	m.edit().SetValue("private SQL")
	m.update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("default startup saved data")
	}
	o.Restore = true
	mock := initialModelWithMock(bigquery.DemoClient{}, true)
	mock.configure(o)
	mock.edit().SetValue("offline only")
	if err := mock.saveSession(); err != nil {
		t.Fatal(err)
	}
	if r := sessionModel(o); r.tabs[0].editor.value != "" {
		t.Fatal("leaked mock SQL")
	}
	o.Restore = false
	other := initialModelWithMock(bigquery.DemoClient{}, true)
	other.configure(o)
	if other.tabs[0].editor.value != "" || other.recovery != nil {
		t.Fatal("disabled recovery read a draft")
	}
}

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func pickAction(t *testing.T, m *model, term string) tea.Cmd {
	t.Helper()
	m.update(tea.KeyMsg{Type: tea.KeyCtrlP})
	m.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(term)})
	if len(m.picker.matches) == 0 {
		t.Fatal("missing action", term)
	}
	return m.update(tea.KeyMsg{Type: tea.KeyEnter})
}

func answer(m *model, s string) tea.Cmd {
	m.input.SetValue(s)
	return m.update(tea.KeyMsg{Type: tea.KeyEnter})
}

func TestProductivityEditingAndFiles(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	m := demoModel("")
	m.configure(Options{PageSize: 5, Project: "sandbox-reporting", SQLFile: "a.sql", SQL: "select 1,2 from t where id = 1"})
	if m.billingProjectID() != "sandbox-reporting" {
		t.Fatal(m.status)
	}
	if _, cmd := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30}); cmd != nil {
		t.Fatal("opening SQL scheduled an action")
	}
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
		m.resize(size[0], size[1])
		m.palette()
		view := m.View()
		if lipgloss.Width(view) > size[0] || lipgloss.Height(view) > size[1] || !strings.Contains(view, "COMMANDS") {
			t.Fatal(view)
		}
		m.update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	pickAction(t, &m, "format SQL")
	e := &m.activeQueryTab().editor
	formatted := "SELECT 1, 2\nFROM t\nWHERE id = 1"
	if e.value != formatted {
		t.Fatal(e.value)
	}
	m.update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	if !strings.HasPrefix(e.value, "select") {
		t.Fatal("undo")
	}
	m.update(tea.KeyMsg{Type: tea.KeyCtrlY})
	if e.value != formatted {
		t.Fatal("redo")
	}
	pickAction(t, &m, "replace all")
	answer(&m, "id")
	answer(&m, "customer_id")
	m.update(tea.KeyMsg{Type: tea.KeyCtrlF})
	answer(&m, "customer_id")
	a, b := e.selection()
	if string([]rune(e.value)[a:b]) != "customer_id" {
		t.Fatal("find")
	}
	pickAction(t, &m, "line comments")
	if !strings.Contains(e.value, "-- WHERE") {
		t.Fatal(e.value)
	}
	path := filepath.Join(dir, "script.sql")
	pickAction(t, &m, "save sql file")
	answer(&m, path)
	expected := e.value
	e.SetValue("DROP TABLE demo")
	pickAction(t, &m, "save sql file")
	answer(&m, path)
	if !strings.Contains(m.prompt, "OVERWRITE") {
		t.Fatal("overwrite unguarded")
	}
	answer(&m, "no")
	m.update(tea.KeyMsg{Type: tea.KeyCtrlO})
	answer(&m, path)
	if len(m.tabs) != 2 || m.activeQueryTab().editor.value != expected || len(m.activeQueryTab().history) != 0 {
		t.Fatal(m.status)
	}
	pickAction(t, &m, "save query in library")
	answer(&m, "reports/monthly")
	pickAction(t, &m, "saved queries")
	if len(m.picker.entries) != 1 {
		t.Fatal(m.status)
	}
	m.update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.activeQueryTab().editor.value != expected {
		t.Fatal("load library")
	}
	m.pinTab()
	m.closeTab()
	if len(m.tabs) != 3 {
		t.Fatal("pinned tab closed")
	}
	m.pinTab()
	m.closeTab()
	m.reopenTab()
	if len(m.tabs) != 3 || m.activeQueryTab().editor.value != expected {
		t.Fatal("reopen")
	}
}

func TestMultipleCursorsUndoAndEscape(t *testing.T) {
	m := demoModel("a\nb\nc")
	e := &m.activeQueryTab().editor
	e.pos = 0
	m.addCursor()
	m.addCursor()
	m.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("東京")})
	if e.value != "東京a\n東京b\n東京c" {
		t.Fatal(e.value)
	}
	m.update(tea.KeyMsg{Type: tea.KeyBackspace})
	if e.value != "東a\n東b\n東c" {
		t.Fatal(e.value)
	}
	m.update(tea.KeyMsg{Type: tea.KeyEsc})
	if len(e.cursors) > 0 {
		t.Fatal("extra cursors remained")
	}
	e.restore(false)
	if e.value != "東京a\n東京b\n東京c" {
		t.Fatal(e.value)
	}
}

func TestHistoryOptInAndClear(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	start := func(enabled bool) model {
		m := demoModel("pages")
		m.configure(Options{PageSize: 5, History: enabled})
		return m
	}
	m := start(false)
	finishDemo(&m, m.execute("script"))
	path := filepath.Join(dir, "bigtui", "history.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("history written without consent")
	}
	m = start(true)
	finishDemo(&m, m.execute("script"))
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	if off := start(false); len(off.past) != 0 {
		t.Fatal("read history while disabled")
	}
	other := start(true)
	other.addTab()
	other.activeQueryTab().editor.SetValue("select 1")
	finishDemo(&other, other.execute("script"))
	other.historyPicker()
	if len(other.picker.entries) != 2 || !strings.Contains(other.picker.entries[1].name, "1025 rows") {
		t.Fatal(other.picker)
	}
	other.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pages")})
	if len(other.picker.matches) != 1 {
		t.Fatal("history search")
	}
	other.update(tea.KeyMsg{Type: tea.KeyEnter})
	if other.activeQueryTab().editor.value != "pages" {
		t.Fatal(other.status)
	}
	m.clearHistory()
	answer(&m, "CLEAR")
	if len(start(true).past) > 0 || len(m.activeQueryTab().history) > 0 {
		t.Fatal("history retained")
	}
	m.update(m.page(1)())
	if m.activeQueryTab().result.Offset != 5 {
		t.Fatal("clear broke page navigation")
	}
}

func TestProjectDiscoveryFavoritesAndSchema(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	loader := &catalogLoaderStub{}
	m := newModelWithLoader([]project.Project{{ID: "project-1"}}, loader)
	m.resize(140, 32)
	cmd := m.discover()
	m.update(cmd())
	if !m.searchOpen || loader.tableCalls != 1 {
		t.Fatal(m.status)
	}
	m.searchInput.SetValue("table-1")
	m.refreshSearch()
	m.selectSearchResult()
	if m.resourceName() != "project-1.dataset-1.table-1" {
		t.Fatal(m.resourceName())
	}
	m.update(m.refreshResource()())
	if loader.resourceCalls != 1 {
		t.Fatal("refresh")
	}
	m = demoModel("")
	m.configure(Options{PageSize: 5})
	m.selectedDataset, m.selectedChild = 0, 0
	m.favorite()
	m.insertColumns()
	if !strings.Contains(m.activeQueryTab().editor.value, "`customer_id`") || !strings.Contains(m.infoView(), "REQUIRED") {
		t.Fatal(m.infoView())
	}
	other := demoModel("")
	other.configure(Options{PageSize: 5})
	other.resources(true)
	other.update(tea.KeyMsg{Type: tea.KeyEnter})
	if other.resourceName() != "sandbox-analytics.events.customers" {
		t.Fatal(other.status)
	}
}

func TestClipboardFailure(t *testing.T) {
	old := writeClipboard
	defer func() { writeClipboard = old }()
	writeClipboard = func(string) error { return errors.New("missing display") }
	m := demoModel("pages")
	finishDemo(&m, m.execute("script"))
	m.update(m.copyResults("cell")())
	if !strings.Contains(m.status, "missing display") {
		t.Fatal(m.status)
	}
	m.update(m.copyResults("all")())
	if !strings.Contains(m.status, "missing display") {
		t.Fatal(m.status)
	}
}

type schemaStub struct{ catalogLoaderStub }

func (*schemaStub) LoadColumns(ctx context.Context, id, dataset, table string) ([]string, error) {
	return []string{"account_id"}, nil
}

func TestLiveColumnLookup(t *testing.T) {
	m := newModelWithLoader([]project.Project{{ID: "region"}}, &schemaStub{})
	m.activeQueryTab().editor.SetValue("SELECT * FROM `region.dataset.table` AS a WHERE a.")
	cmd := m.refreshCompletion()
	if cmd == nil {
		t.Fatal("no schema command")
	}
	m.update(cmd())
	if !m.completionOpen || m.completionItems[0].Label != "account_id" {
		t.Fatal(m.completionItems)
	}
}

func TestInsertColumnsOnDemandAndIgnoreLateSchema(t *testing.T) {
	for _, changed := range []bool{false, true} {
		m := newModelWithLoader([]project.Project{{ID: "region", Resources: []project.Resource{
			{Kind: "dataset", Name: "events", Children: []project.Resource{{Name: "customer", Kind: "table"}}},
		}}}, &schemaStub{})
		m.selectedDataset, m.selectedChild = 0, 0
		cmd := m.insertColumns()
		if cmd == nil {
			t.Fatal("missing schema read")
		}
		if changed {
			m.activeQueryTab().editor.SetValue("new text")
		}
		m.update(cmd())
		sql := m.activeQueryTab().editor.value
		if changed && sql != "new text" || !changed && sql != "SELECT `account_id`\nFROM `region.events.customer`" {
			t.Fatal(sql)
		}
	}
}

func TestCopyScope(t *testing.T) {
	old := writeClipboard
	defer func() { writeClipboard = old }()
	var copied string
	writeClipboard = func(s string) error { copied = s; return nil }
	m := demoModel("details")
	m.pageSize = 3
	finishDemo(&m, m.execute("script"))
	m.filterPage()
	answer(&m, "Grace")
	m.activeQueryTab().resultColumn = 1
	for _, scope := range []string{"cell", "row", "page", "all"} {
		m.update(m.copyResults(scope)())
		if !strings.Contains(copied, "Grace") {
			t.Fatal(scope, copied)
		}
		if scope == "cell" && copied != "Grace" || scope == "row" && strings.Contains(copied, "profile\t") || (scope == "all") != strings.Contains(copied, "Ida") {
			t.Fatal(scope, copied)
		}
	}
}

func TestUnknownProjectNeverRunsOnFallback(t *testing.T) {
	m := demoModel("SELECT 1")
	m.configure(Options{PageSize: 5, Project: "missing"})
	if m.billingProjectID() != "" || m.execute("script") != nil || len(m.tabs[0].history) != 0 {
		t.Fatal(m.status)
	}
}

func TestReplaceFromFindPromptDoesNotExecute(t *testing.T) {
	m := demoModel("select a,a")
	m.update(tea.KeyMsg{Type: tea.KeyCtrlF})
	m.input.SetValue("a")
	m.update(tea.KeyMsg{Type: tea.KeyCtrlR})
	answer(&m, "b")
	if m.tabs[0].editor.value != "select b,b" || len(m.tabs[0].history) != 0 {
		t.Fatal(m.status)
	}
}

func TestAltEInsertsExplicitColumns(t *testing.T) {
	m := newMockModel()
	m.resize(100, 30)
	m.focus = focusProjects
	m.applyFocus()
	m.tabs[0].editor.SetValue("-- report\n")
	key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}, Alt: true}
	m, _ = send(m, key)
	if m.tabs[0].editor.value != "-- report\n" || m.focus != focusProjects {
		t.Fatal("Alt+E changed the query without a selected table")
	}
	m.selectedDataset, m.selectedChild = 0, 0
	if !strings.Contains(m.shortcutView(), "Alt+E Insert explicit column list") {
		t.Fatal(m.shortcutView())
	}
	m, cmd := send(m, key)
	want := "-- report\nSELECT `customer_id`, `name`, `segment`\nFROM `sandbox-analytics.events.customers`"
	if cmd != nil || m.focus != focusEditor || m.tabs[0].editor.value != want || len(m.tabs[0].history) != 0 {
		t.Fatalf("unexpected Alt+E result %q, focus %v", m.tabs[0].editor.value, m.focus)
	}
	m, _ = press(m, tea.KeyCtrlZ)
	if m.tabs[0].editor.value != "-- report\n" {
		t.Fatal("insertion must be one undo step")
	}
}

package app

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/project"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Find the actual rendered terminal cells, independently of the hit tests.
func screenPoint(t *testing.T, m model, label string) image.Point {
	t.Helper()
	for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if i := strings.Index(line, label); i >= 0 {
			return image.Pt(lipgloss.Width(line[:i]), y)
		}
	}
	t.Fatalf("missing %q in\n%s", label, m.View())
	return image.Point{}
}

func pointer(m *model, point image.Point, button tea.MouseButton) tea.Cmd {
	return m.update(tea.MouseMsg{X: point.X, Y: point.Y, Button: button, Action: tea.MouseActionPress})
}

func TestClickSQLPosition(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
		m := newMockModel()
		m.resize(size[0], size[1])
		e := &m.tabs[0].editor
		prefix := strings.Repeat("SELECT 1;\n", 25) + strings.Repeat("x", e.width-e.gutter()) + "東京\t"
		e.SetValue(prefix + "target\nlast")
		e.anchor, e.selecting = 0, true
		m.focus = focusProjects
		m.applyFocus()
		p := screenPoint(t, m, "target")
		pointer(&m, p, tea.MouseButtonLeft)
		if e.pos != len([]rune(prefix)) || e.selecting || !e.focused {
			t.Fatalf("size %v cursor=%d", size, e.pos)
		}
		if screenPoint(t, m, "target") != p {
			t.Fatal("viewport moved on click")
		}
		m.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
		if e.value != prefix+"!target\nlast" {
			t.Fatal(e.value)
		}
		wide := screenPoint(t, m, "東京")
		wide.X++
		pointer(&m, wide, tea.MouseButtonLeft)
		if !strings.HasPrefix(string([]rune(e.value)[e.pos:]), "東京") {
			t.Fatal("second half of wide character")
		}
		p.X += 12
		pointer(&m, p, tea.MouseButtonLeft)
		if string([]rune(e.value)[e.pos:]) != "\nlast" {
			t.Fatal("click after text should move to line end")
		}
	}
}

func TestExplorerMouseLoadsTogglesAndSelects(t *testing.T) {
	loader := &catalogLoaderStub{}
	m := newModelWithLoader([]project.Project{{ID: "first"}, {ID: "second"}}, loader)
	m.resize(150, 40)
	click := func(label string) tea.Cmd { return pointer(&m, screenPoint(t, m, label), tea.MouseButtonLeft) }
	run := func(cmd tea.Cmd) {
		if cmd == nil {
			t.Fatal("missing load command")
		}
		m.update(cmd())
	}
	cmd := click("second")
	if m.active != 1 || !m.expanded[1] || m.billingProject != 0 || m.focus != focusProjects {
		t.Fatal("wrong project")
	}
	if click("Loading datasets") != nil || !m.expanded[1] {
		t.Fatal("loading row was actionable")
	}
	run(cmd)
	cmd = click("dataset-1")
	if click("Loading tables") != nil || !m.datasetExpanded(1, 0) {
		t.Fatal("loading row toggled dataset")
	}
	run(cmd)
	if click("table-1") != nil || m.selectedChild != 0 || m.selectedDataset != 0 || m.showInfo {
		t.Fatal("click should only select the table")
	}
	if name, _ := m.contextInfo(); name != "second.dataset-1.table-1" {
		t.Fatal(name)
	}
	click("dataset-1")
	if m.datasetExpanded(1, 0) || m.selectedChild != -1 {
		t.Fatal("dataset failed to collapse")
	}
	if click("dataset-1") != nil {
		t.Fatal("reloaded cached dataset")
	}
	click("second")
	if m.expanded[1] || m.selectedDataset != -1 {
		t.Fatal("project failed to collapse")
	}
	if click("second") != nil || loader.tableCalls != 1 || loader.datasetCalls != 1 {
		t.Fatal("reloaded cached project")
	}
}

func TestExplorerWheelAndClickAfterScrolling(t *testing.T) {
	m := newMockModel()
	m.resize(120, 24)
	m.expanded[0], m.expandedDataset[datasetKey(0, 0)] = true, true
	dataset := &m.projects[0].Resources[0]
	dataset.Children = nil
	for i := 0; i < 35; i++ {
		dataset.Children = append(dataset.Children, project.Resource{Name: fmt.Sprintf("item_%02d", i), Kind: "table"})
	}
	p := screenPoint(t, m, "item_02")
	pointer(&m, p, tea.MouseButtonWheelDown)
	if m.focus != focusEditor || m.projectScroll != 3 {
		t.Fatal("wheel should scroll without taking keyboard focus")
	}
	pointer(&m, screenPoint(t, m, "item_12"), tea.MouseButtonLeft)
	if m.selectedChild != 12 || m.active != 0 || m.selectedDataset != 0 {
		t.Fatal("wrong item after scroll")
	}
}

func TestClickResultAndScrollAcrossPages(t *testing.T) {
	m := demoModel("pages")
	m.resize(140, 32)
	m.pageSize = 15
	finishDemo(&m, m.execute("script"))
	tab := m.activeQueryTab()
	p := screenPoint(t, m, "Grace Hopper")
	pointer(&m, p, tea.MouseButtonWheelDown)
	if m.focus != focusEditor || tab.resultTop != 3 {
		t.Fatalf("top %d", tab.resultTop)
	}
	p = screenPoint(t, m, "Ravi Shah")
	pointer(&m, p, tea.MouseButtonLeft)
	if tab.resultRow != 3 || tab.resultColumn != 1 || m.focus != focusResults {
		t.Fatal("wrong cell")
	}
	pointer(&m, screenPoint(t, m, "name"), tea.MouseButtonLeft)
	pointer(&m, image.Pt(p.X-1, p.Y), tea.MouseButtonLeft)
	if tab.resultRow != 3 || tab.resultColumn != 1 {
		t.Fatal("header or gap selected a cell")
	}
	var cmd tea.Cmd
	for i := 0; i < 10 && cmd == nil; i++ {
		cmd = pointer(&m, p, tea.MouseButtonWheelDown)
	}
	if cmd == nil || pointer(&m, p, tea.MouseButtonWheelDown) != nil {
		t.Fatal("expected one page request")
	}
	m.update(cmd())
	if tab.result.Offset != 15 || tab.resultColumn != 1 || tab.resultRow != 0 || len(tab.history) != 1 {
		t.Fatal("next page")
	}
	cmd = pointer(&m, p, tea.MouseButtonWheelUp)
	if cmd == nil {
		t.Fatal("previous page")
	}
	m.update(cmd())
	if tab.result.Offset != 0 || tab.resultColumn != 1 || tab.resultRow != 14 {
		t.Fatal("previous page should open at its bottom")
	}
	for i := 0; i < 15; i++ {
		if pointer(&m, p, tea.MouseButtonWheelUp) != nil {
			t.Fatal("requested negative page")
		}
	}
	if tab.resultTop != 0 {
		t.Fatal("did not return to top")
	}
}

func TestClickHorizontallyScrolledResult(t *testing.T) {
	m := newMockModel()
	m.resize(100, 30)
	values := make([]string, 14)
	for i := range values {
		values[i] = fmt.Sprintf("東京_%02d", i)
	}
	m.setResult(0, bigquery.Result{Columns: make([]string, len(values)), Rows: []bigquery.Row{{Values: values}}})
	m.moveResultColumn(13)
	p := screenPoint(t, m, "東京_11")
	pointer(&m, p, tea.MouseButtonLeft)
	if m.tabs[0].resultColumn != 11 || screenPoint(t, m, "東京_11") != p {
		t.Fatal("wrong column or scroll jump")
	}
	m.maximize()
	pointer(&m, screenPoint(t, m, "東京_12"), tea.MouseButtonLeft)
	if m.tabs[0].resultColumn != 12 {
		t.Fatal("wrong column after zoom")
	}
}

func TestTablePreviewWheelAndSelection(t *testing.T) {
	m := newMockModel()
	m.resize(80, 24)
	m.focus = focusProjects
	m.selectedDataset, m.selectedChild = 0, 0
	child := &m.projects[0].Resources[0].Children[0]
	child.Columns = []string{"first_long_column", "second_long_column", "third_long_column", "fourth_long_column"}
	child.Preview = [][]string{{"one", "two", "three", "東京 four"}, {"one", "two", "three", "fifth"}}
	m.update(tea.KeyMsg{Type: tea.KeyEnter})
	p := image.Pt(12, 9)
	for i := 0; i < 50; i++ {
		pointer(&m, p, tea.MouseButtonWheelDown)
	}
	if m.infoScroll == 0 {
		t.Fatal("preview not scrolled")
	}
	pointer(&m, screenPoint(t, m, "東京 four"), tea.MouseButtonLeft)
	if m.previewRow != 0 || m.previewColumn != 3 || !m.showInfo || m.focus != focusProjects {
		t.Fatalf("selected %d %d", m.previewRow, m.previewColumn)
	}
	last := m.infoScroll
	pointer(&m, p, tea.MouseButtonWheelUp)
	if m.infoScroll >= last {
		t.Fatal("could not scroll back immediately")
	}
	m.update(tea.KeyMsg{Type: tea.KeyEsc})
	m.update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.previewRow != -1 || m.infoScroll != 0 {
		t.Fatal("stale preview state")
	}
}

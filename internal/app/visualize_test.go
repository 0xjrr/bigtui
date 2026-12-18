package app

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func atlasModel(t *testing.T) model {
	t.Helper()
	r, err := (bigquery.OfflineClient{}).Query(context.Background(), "", "atlas")
	if err != nil {
		t.Fatal(err)
	}
	m := newMockModel()
	m.resize(140, 40)
	m.tabs[0].editor.SetValue("atlas")
	m.setResult(0, r)
	return m
}

func altVisualKey() tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune("a")} }

func TestVisualizeWorkspaceAndKeyboard(t *testing.T) {
	m := atlasModel(t)
	m.focus = focusResults
	m.applyFocus()
	m.tabs[0].resultRow = 1
	m.tabs[0].resultColumn = 3
	before := m.View()
	m, cmd := send(m, altVisualKey())
	if cmd != nil || m.viz == nil || m.viz.mode != mapMode || len(m.viz.data) != 7 || !strings.Contains(m.View(), "MultiPolygon") {
		t.Fatal("did not open on selected geography")
	}
	if m.viz.row() != 1 || m.viz.fieldName(0) != "boundary" {
		t.Fatal("wrong row or column")
	}
	m, _ = typeRunes(m, 'f')
	m, _ = typeRunes(m, '+')
	if !strings.Contains(m.View(), "Single row  ·  2×") {
		t.Fatal("isolate/zoom")
	}
	m, _ = typeRunes(m, '0')
	m, _ = press(m, tea.KeyRight)
	if m.viz.camera.Solo || m.viz.camera.Zoom != 0 || m.viz.fieldName(0) != "hub" || m.viz.data[0].Shape.Kind != "Point" {
		t.Fatal("wrong geometry field")
	}
	m, _ = typeRunes(m, '2')
	if !strings.Contains(m.View(), "revenue by district") {
		t.Fatal("bar defaults")
	}
	m, _ = press(m, tea.KeyTab)
	m, _ = press(m, tea.KeyEnter)
	m, _ = press(m, tea.KeyUp)
	if !strings.Contains(m.View(), "CHOOSE COLUMN") {
		t.Fatal("missing field chooser")
	}
	m, _ = press(m, tea.KeyEnter)
	if !strings.Contains(m.View(), "orders by district") || m.viz.data[0].Y != 84 {
		t.Fatal("wrong measure")
	}
	m, _ = typeRunes(m, '3')
	if !strings.Contains(m.View(), "Page order") {
		t.Fatal("line chart")
	}
	m, _ = typeRunes(m, '4')
	if m.viz.data[0].X != 84 || m.viz.data[0].Y != 6480 {
		t.Fatal("scatter axes")
	}
	m, _ = press(m, tea.KeyCtrlR)
	m, _ = press(m, tea.KeyCtrlW)
	m, _ = press(m, tea.KeyEscape)
	if m.viz != nil || m.focus != focusResults || m.View() != before || len(m.tabs[0].history) != 0 {
		t.Fatal("lost original result selection or ran SQL")
	}
	pickAction(t, &m, "visualize")
	if m.viz == nil || m.viz.mode != scatterMode {
		t.Fatal("palette or restore failed")
	}
	m, _ = send(m, altVisualKey())
	m.setResult(0, bigqueryResult())
	m.visualize()
	if m.viz.mode != barMode || m.viz.fieldName(0) != "name" {
		t.Fatal("old columns leaked into new results")
	}
}

func TestVisualizeOfflineMapControls(t *testing.T) {
	r, err := (bigquery.OfflineClient{}).Query(context.Background(), "", "world")
	if err != nil {
		t.Fatal(err)
	}
	m := newMockModel()
	m.resize(140, 40)
	m.setResult(0, r)
	before := m.View()
	m, _ = send(m, altVisualKey())
	m, _ = typeRunes(m, 'w')
	v := m.viz
	if !v.camera.World || !strings.Contains(m.View(), "Local · World") || len(v.data) != 7 {
		t.Fatal("missing world fixture or local overview")
	}
	m, _ = typeRunes(m, '-')
	if v.camera.Zoom != 0 {
		t.Fatal("zoomed past world")
	}
	for i := 0; i < 8; i++ {
		m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelUp, X: 70, Y: 14, Action: tea.MouseActionPress})
		if v.camera.Zoom != i+1 || v.row() != 0 {
			t.Fatal("wheel did not zoom on London")
		}
	}
	if !strings.Contains(m.View(), "Local · Roads") {
		t.Fatal("expected local roads")
	}
	m, _ = press(m, tea.KeyShiftRight)
	if v.camera.PanX <= 0 {
		t.Fatal("keyboard pan")
	}
	x := v.camera.PanX
	for i, action := range []tea.MouseAction{tea.MouseActionPress, tea.MouseActionMotion, tea.MouseActionRelease} {
		m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, X: 70 + i, Y: 14 + i, Action: action})
	}
	if v.dragOrigin != nil || v.camera.PanX >= x || v.camera.PanY <= 0 {
		t.Fatal("drag or release")
	}
	m, _ = typeRunes(m, 'b')
	if !strings.Contains(m.View(), "Basemap off") || !strings.Contains(m.View(), "◆") {
		t.Fatal("toggle hid result")
	}
	m, _ = typeRunes(m, 'f')
	if !v.camera.Solo || !v.camera.Plain || v.camera.PanX != 0 || v.camera.PanY != 0 {
		t.Fatal("isolate lost layer setting or kept pan")
	}
	m, _ = typeRunes(m, 'b')
	m, _ = typeRunes(m, '0')
	if v.camera.Solo || v.camera.World || v.camera.Plain || v.camera.Zoom != 0 {
		t.Fatal("did not fit page")
	}
	m, _ = press(m, tea.KeyEscape)
	if before != m.View() || len(m.tabs[0].history) != 0 {
		t.Fatal("map changed workspace")
	}
}

func TestVisualizeMouseAndPageScope(t *testing.T) {
	m := atlasModel(t)
	tab := m.activeQueryTab()
	tab.result.Offset = 30
	tab.result.Total = 130
	tab.sortColumn = 2
	tab.filter = "side"
	tab.applyPageTools()
	m.visualize()
	if len(m.viz.data) != 1 || m.viz.rows[0] != 37 || !strings.Contains(m.View(), "1 visible / 130 total") {
		t.Fatal("unexpected page scope")
	}
	click := func(x, y int) {
		m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonLeft, X: x, Y: y, Action: tea.MouseActionPress})
	}
	click(6, 6)
	click(7, 6)
	if m.viz.fieldName(0) != "hub" {
		t.Fatal("wrong geometry choice")
	}
	click(14, 1)
	click(5, 9)
	click(5, 5)
	if m.viz.mode != barMode || m.viz.fieldName(1) != "orders" || m.viz.data[0].Y != 96 {
		t.Fatal("chart picker")
	}
	click(39, 1)
	if m.viz.mode != scatterMode {
		t.Fatal("chart tab")
	}
	m.visualKey("esc")
	m.resetPage()
	m.visualize()
	m.handleMouse(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if m.viz.row() != 1 || tab.resultRow != 0 {
		t.Fatal("wheel changed the grid")
	}
}

func TestVisualizeEmptyInvalidAndRemap(t *testing.T) {
	m := newMockModel()
	m.resize(80, 24)
	m.bindings = map[string]string{"visualize_results": "f11"}
	m, _ = press(m, tea.KeyF11)
	if m.viz != nil || !strings.Contains(m.status, "No visible") {
		t.Fatal("empty results opened")
	}
	m.setResult(0, bigquery.Result{Columns: []string{"label", "value", "geo"}, Types: []string{"STRING", "FLOAT64", "GEOGRAPHY"}, Rows: []bigquery.Row{
		{Values: []string{"x", "3", "POINT (1 2)"}},
		{Values: []string{"y", "NaN", "POINT EMPTY"}},
		{Values: []string{"z", "Inf", "junk"}},
		{Values: []string{"t", "5", "POINT (3 4)"}, Null: []bool{false, true, true}},
		{},
	}})
	m, _ = send(m, altVisualKey())
	if m.viz != nil || !strings.Contains(m.shortcutView(), "F11 Visualize results") {
		t.Fatal("stale shortcut")
	}
	m, _ = press(m, tea.KeyF11)
	if len(m.viz.data) != 1 || m.viz.skipped != 4 {
		t.Fatal("map skips")
	}
	m.visualKey("2")
	if len(m.viz.data) != 1 || m.viz.skipped != 4 {
		t.Fatal("chart skips")
	}
	m.visualKey("f11")
	m.setResult(0, bigquery.Result{Columns: []string{"geo"}, Rows: []bigquery.Row{{Values: []string{`{"type":"Point","coordinates":[10,20]}`}}}})
	m.visualize()
	if m.viz.mode != mapMode || m.viz.data[0].Shape.Kind != "Point" {
		t.Fatal("GeoJSON detection")
	}
	m.visualKey("2")
	if !strings.Contains(m.View(), "No plottable rows") {
		t.Fatal("no measure guidance")
	}
}

func TestVisualizeThemesAndSizes(t *testing.T) {
	old := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(old)
	defer theme.Use("dark")
	lipgloss.SetColorProfile(termenv.TrueColor)
	m := atlasModel(t)
	m.visualize()
	for _, name := range []string{"dark", "light", "terminal"} {
		if err := theme.Use(name); err != nil {
			t.Fatal(err)
		}
		for _, size := range [][2]int{{64, 20}, {80, 24}, {100, 30}, {120, 40}, {140, 40}, {160, 50}} {
			m.resize(size[0], size[1])
			for mode := range plotNames {
				m.viz.changeMode(mode)
				for _, list := range []bool{false, true} {
					m.viz.choosing = list
					screen := m.View()
					if lipgloss.Width(screen) != m.width || lipgloss.Height(screen) != m.height {
						t.Fatalf("%s at %v list=%v got %dx%d", plotNames[mode], size, list, lipgloss.Width(screen), lipgloss.Height(screen))
					}
				}
			}
		}
	}
	m.resize(45, 12)
	if !strings.Contains(m.View(), "Resize") {
		t.Fatal("tiny terminal")
	}
	m.viz.result.Total = math.MaxUint64
	m.resize(64, 20)
	if lipgloss.Width(m.View()) > 64 {
		t.Fatal("scope overflow")
	}
}

func TestVisualizePagedGeometryAndNumericLine(t *testing.T) {
	ctx := context.Background()
	job, err := (bigquery.DemoClient{}).Start(ctx, "sandbox", "atlas", 0)
	if err != nil {
		t.Fatal(err)
	}
	page, err := job.Page(ctx, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	m := newMockModel()
	m.resize(80, 24)
	m.setResult(0, page)
	m.visualize()
	v := m.viz
	if len(v.data) != 2 || v.rows[0] != 5 || v.data[0].Label != "Westport" || v.data[1].Shape.Kind != "MultiLineString" {
		t.Fatal("incorrect page data")
	}
	v.changeMode(lineMode)
	v.choose(1, true)
	if !v.numericX || v.data[0].X != 38 || v.data[1].X != 132 || v.data[0].Y != 2970 {
		t.Fatal("incorrect numeric X scale")
	}
	if !strings.Contains(m.View(), "2 visible / 7 total") {
		t.Fatal("missing page scope")
	}
}

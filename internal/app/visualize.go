package app

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/0xjrr/bigtui/internal/bigquery"
	"github.com/0xjrr/bigtui/internal/visual"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const (
	mapMode = iota
	barMode
	lineMode
	scatterMode
)

var plotNames = []string{"Map", "Bars", "Line", "Scatter"}
var fieldNames = [][2]string{{"Geometry", "Label"}, {"Category", "Value"}, {"X · category / number", "Y · value"}, {"X · number", "Y · number"}}

type plotConfig struct {
	mode   int
	fields [4][2]int
}

type visualization struct {
	plotConfig
	camera     visual.Camera
	dragOrigin *image.Point
	// References the current page only. Filters preserve the original row numbers.
	result                       bigquery.Result
	rows                         []uint64
	numbers, geographies, labels []int
	field, cursor, selected      int
	choosing, numericX           bool
	data                         []visual.Datum
	skipped, limited             int
}

func cleanLabel(s string) string {
	return strings.Join(strings.FieldsFunc(ansi.Strip(s), func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }), " ")
}

func number(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

func (m *model) visualize() {
	t := m.activeQueryTab()
	if t.running() || t.paging {
		m.status = "Wait for the result page to finish loading"
		return
	}
	if len(t.result.Rows) == 0 || len(t.result.Columns) == 0 {
		m.status = "No visible rows to visualize · run a query or clear the page filter"
		return
	}
	m.closeCompletion()
	v := &visualization{result: t.result}
	for i := range t.result.Rows {
		v.rows = append(v.rows, t.rowNumber(i))
	}
	v.defaults(t.resultColumn)
	if t.plot != nil {
		v.plotConfig = *t.plot
	}
	v.rebuild(t.resultRow)
	m.viz = v
}

func (v *visualization) defaults(current int) {
	r := v.result
	label := -1
	for col := range r.Columns {
		geo := col < len(r.Types) && r.Types[col] == "GEOGRAPHY"
		num := numeric(r, col)
		if !geo && !num {
			for _, row := range r.Rows {
				if nullAt(row, col) || row.Values[col] == "" {
					continue
				}
				s := row.Values[col]
				if _, ok := number(s); ok {
					num = true
					break
				}
				if strings.ContainsAny(s, "({") {
					if _, ok := visual.Parse(s); ok {
						geo = true
						break
					}
				}
			}
		}
		if geo {
			v.geographies = append(v.geographies, col)
		} else {
			v.labels = append(v.labels, col)
			if num {
				v.numbers = append(v.numbers, col)
			} else if label == -1 {
				label = col
			}
		}
	}
	v.labels = append(v.labels, -1)
	g, x, y := -1, -1, -1
	v.mode = barMode
	if len(v.geographies) > 0 {
		v.mode = mapMode
		g = v.geographies[0]
		if slices.Contains(v.geographies, current) {
			g = current
		}
	}
	if n := len(v.numbers); n > 0 {
		y = v.numbers[n-1]
		if slices.Contains(v.numbers, current) && (current != 0 || !strings.HasSuffix(strings.ToLower(r.Columns[0]), "id")) {
			y = current
		}
		for _, col := range v.numbers {
			if col != y {
				x = col
				break
			}
		}
	}
	v.fields = [4][2]int{{g, label}, {label, y}, {label, y}, {x, y}}
}

func (v *visualization) choices() []int {
	switch {
	case v.mode == mapMode && v.field == 0:
		return v.geographies
	case v.mode == mapMode || v.field == 0 && v.mode != scatterMode:
		return v.labels
	case v.field == 0:
		return append(slices.Clone(v.numbers), -1)
	default:
		return v.numbers
	}
}

func (v *visualization) columnName(col int) string {
	if col < 0 {
		return "Row number"
	}
	return cleanLabel(v.result.Columns[col])
}

func (v *visualization) fieldName(index int) string {
	col := v.fields[v.mode][index]
	if col < 0 && (index == 0 && v.mode == mapMode || index == 1 && v.mode != mapMode) {
		return "Unavailable"
	}
	return v.columnName(col)
}

func (v *visualization) row() int {
	if len(v.data) == 0 {
		return 0
	}
	return v.data[v.selected].Row
}

func (v *visualization) rebuild(preferred int) {
	a, b := v.fields[v.mode][0], v.fields[v.mode][1]
	v.data = nil
	v.selected, v.skipped, v.limited = 0, 0, 0
	v.resetMap()
	v.numericX = v.mode == scatterMode || v.mode == lineMode && slices.Contains(v.numbers, a)
	budget := 8 << 20
	for i, r := range v.result.Rows {
		d := visual.Datum{Row: i, X: float64(i), Label: fmt.Sprint(v.rows[i])}
		if v.mode == mapMode {
			if a < 0 || nullAt(r, a) {
				v.skipped++
				continue
			}
			raw := r.Values[a]
			if len(raw) > budget || len(raw) > 4<<20 {
				v.limited++
				continue
			}
			budget -= len(raw)
			var ok bool
			d.Shape, ok = visual.Parse(raw)
			if !ok {
				v.skipped++
				continue
			}
			if b >= 0 && !nullAt(r, b) {
				d.Label = cleanLabel(r.Values[b])
			}
		} else {
			if b < 0 || nullAt(r, b) || a >= 0 && nullAt(r, a) {
				v.skipped++
				continue
			}
			var ok bool
			if d.Y, ok = number(r.Values[b]); !ok {
				v.skipped++
				continue
			}
			if a >= 0 {
				d.Label = cleanLabel(r.Values[a])
			}
			if v.numericX {
				d.X, ok = number(d.Label)
				if !ok {
					v.skipped++
					continue
				}
			}
		}
		if i == preferred {
			v.selected = len(v.data)
		}
		v.data = append(v.data, d)
	}
}

func (v *visualization) changeMode(mode int) {
	v.choosing = false
	if mode == v.mode {
		return
	}
	row := v.row()
	v.mode, v.field = mode, 0
	v.rebuild(row)
}

func (v *visualization) choose(delta int, commit bool) {
	options := v.choices()
	if len(options) == 0 {
		return
	}
	if !v.choosing {
		v.cursor = max(0, slices.Index(options, v.fields[v.mode][v.field]))
	}
	v.cursor = (v.cursor + len(options) + delta) % len(options)
	v.choosing = !commit
	if commit {
		row := v.row()
		v.fields[v.mode][v.field] = options[v.cursor]
		v.rebuild(row)
	}
}

func (v *visualization) move(delta int) {
	if v.choosing {
		v.choose(delta, false)
		return
	}
	if n := len(v.data); n > 0 {
		v.selected = (v.selected + delta + n) % n
	}
}

func (v *visualization) resetMap() {
	v.camera = visual.Camera{Plain: v.camera.Plain}
	v.dragOrigin = nil
}

func (m *model) zoomMap(delta int) {
	v := m.viz
	v.camera.ZoomBy(v.data, v.selected, m.width-m.visualSidebar()-5, m.height-8, delta)
}

func (m *model) visualKey(key string) {
	v := m.viz
	v.dragOrigin = nil
	switch key {
	case "esc", "q", "ctrl+c", m.binding("alt+a"):
		if key == "esc" && v.choosing {
			v.choosing = false
			return
		}
		config := v.plotConfig
		m.activeQueryTab().plot = &config
		m.viz = nil
	case "1", "2", "3", "4":
		v.changeMode(int(key[0] - '1'))
	case "tab", "shift+tab":
		v.choosing = false
		v.field = 1 - v.field
	case "enter":
		v.choose(0, v.choosing)
	case "left", "right":
		delta := 1
		if key == "left" {
			delta = -1
		}
		v.choose(delta, true)
	case "up", "k":
		v.move(-1)
	case "down", "j":
		v.move(1)
	default:
		if v.mode != mapMode || v.choosing {
			return
		}
		switch key {
		case "+", "=":
			m.zoomMap(1)
		case "-":
			m.zoomMap(-1)
		case "0":
			v.resetMap()
		case "w", "W":
			v.resetMap()
			v.camera.World = true
			v.camera.Plain = false
		case "b", "B":
			v.camera.Plain = !v.camera.Plain
		case "f", "F":
			solo := !v.camera.Solo
			v.resetMap()
			v.camera.Solo = solo
		case "shift+left":
			v.camera.PanX -= .2
		case "shift+right":
			v.camera.PanX += .2
		case "shift+up":
			v.camera.PanY += .2
		case "shift+down":
			v.camera.PanY -= .2
		}
	}
}

func (m *model) visualMouse(msg tea.MouseMsg) {
	v := m.viz
	if m.width < 64 || m.height < 20 {
		v.dragOrigin = nil
		return
	}
	if v.dragOrigin != nil && msg.Action != tea.MouseActionPress {
		dx, dy := msg.X-v.dragOrigin.X, msg.Y-v.dragOrigin.Y
		v.camera.PanX -= float64(dx) / float64(m.width-m.visualSidebar()-5)
		v.camera.PanY += float64(dy) / float64(m.height-10)
		*v.dragOrigin = image.Pt(msg.X, msg.Y)
		if msg.Action == tea.MouseActionRelease {
			v.dragOrigin = nil
		}
		return
	}
	if msg.Action != tea.MouseActionPress {
		return
	}
	v.dragOrigin = nil
	if v.mode == mapMode && !v.choosing && msg.X >= m.visualSidebar()+3 && msg.X < m.width-2 && msg.Y >= 6 && msg.Y < m.height-4 {
		switch msg.Button {
		case tea.MouseButtonLeft:
			p := image.Pt(msg.X, msg.Y)
			v.dragOrigin = &p
		case tea.MouseButtonWheelUp:
			m.zoomMap(1)
		case tea.MouseButtonWheelDown:
			m.zoomMap(-1)
		}
		return
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		v.move(-1)
	case tea.MouseButtonWheelDown:
		v.move(1)
	case tea.MouseButtonLeft:
		if msg.Y == 1 && msg.X >= 1 && msg.X < 1+len(plotNames)*12 {
			v.changeMode((msg.X - 1) / 12)
			return
		}
		if msg.X < 1 || msg.X >= m.visualSidebar()-1 {
			v.choosing = false
			return
		}
		y := msg.Y - 3
		if v.choosing {
			idx := v.listStart(m.height-6) + y - 2
			if y >= 2 && y < m.height-6 && idx >= 0 && idx < len(v.choices()) {
				v.cursor = idx
				v.choose(0, true)
			} else {
				v.choosing = false
			}
		} else if y >= 2 && y <= 6 {
			v.field = (y - 2) / 3
			v.choose(0, false)
		}
	}
}

package visual

import (
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestGeometryFamilies(t *testing.T) {
	for _, tc := range []struct {
		kind, wkt, json string
		parts           int
	}{
		{"Point", "POINT (1 2)", `[1,2]`, 1},
		{"LineString", "LINESTRING (0 1,3 4)", `[[0,1],[3,4]]`, 1},
		{"Polygon", "POLYGON ((0 0,3 0,3 3,0 0))", `[[[0,0],[3,0],[3,3],[0,0]]]`, 1},
		{"MultiPoint", "MULTIPOINT ((1 1),(2 2))", `[[1,1],[2,2]]`, 2},
		{"MultiLineString", "MULTILINESTRING ((0 0,1 1),(2 2,3 3))", `[[[0,0],[1,1]],[[2,2],[3,3]]]`, 2},
		{"MultiPolygon", "MULTIPOLYGON (((0 0,1 0,1 1,0 0)),((2 2,3 2,3 3,2 2)))", `[[[[0,0],[1,0],[1,1],[0,0]]],[[[2,2],[3,2],[3,3],[2,2]]]]`, 2},
		{"GeometryCollection", "GEOMETRYCOLLECTION(POINT (0 1),MULTIPOINT(1 1,2 2), LINESTRING(2 3,4 5))", `[{"type":"Point","coordinates":[0,1]},{"type":"MultiPoint","coordinates":[[1,1],[2,2]]},{"type":"LineString","coordinates":[[2,3],[4,5]]}]`, 4},
	} {
		key := "coordinates"
		if tc.kind == "GeometryCollection" {
			key = "geometries"
		}
		for _, src := range []string{tc.wkt, `{"type":"` + tc.kind + `","` + key + `":` + tc.json + "}"} {
			shape, ok := Parse(src)
			if !ok || shape.Kind != tc.kind || len(shape.Parts) != tc.parts {
				t.Fatalf("%s: %+v", src, shape)
			}
			for _, zoom := range []int{0, 3} {
				lines := Map([]Datum{{Shape: shape, Label: "東京"}}, 0, 48, 14, Camera{Zoom: zoom, Solo: true})
				if len(lines) != 14 || !strings.Contains(strings.Join(lines, ""), "◆") {
					t.Fatal("missing marker", src)
				}
				for _, l := range lines {
					if lipgloss.Width(l) != 48 {
						t.Fatal("width", src, l)
					}
				}
			}
		}
	}
}

func TestEmptyOrInvalidGeography(t *testing.T) {
	for _, s := range []string{"", "NULL", "POINT EMPTY", "GEOMETRYCOLLECTION EMPTY", "POINT(1 100)", "LINESTRING(1 2)", "POLYGON((0 0,2 2,2 0,3 1))", "{", "not a shape", `{"type":"Point","coordinates":[]}`} {
		if _, ok := Parse(s); ok {
			t.Errorf("accepted %s", s)
		}
	}
}

func TestPolygonHolesAndSeparatedParts(t *testing.T) {
	shape, ok := Parse("POLYGON ((0 0,0 4,4 4,4 0,0 0),(1 1,1 3,3 3,3 1,1 1))")
	if !ok || len(shape.Parts) != 1 || len(shape.Parts[0].Paths) != 2 {
		t.Fatal("missing interior ring")
	}
	c := newCanvas(32, 16)
	c.polygon([][]pixel{{{0, 0}, {63, 0}, {63, 63}, {0, 63}, {0, 0}}, {{16, 16}, {48, 16}, {48, 48}, {16, 48}, {16, 16}}}, fill)
	if c.at(5, 5).dots == 0 || c.at(33, 33).dots != 0 {
		t.Fatal("hole filled")
	}
	shape, ok = Parse("MULTILINESTRING((1 1,2 1),(4 1,5 1))")
	if !ok {
		t.Fatal("multi")
	}
	for _, line := range Map([]Datum{{Shape: shape}}, 0, 80, 20, Camera{Plain: true})[1:19] {
		cells := []rune(line)
		for _, r := range cells[34:46] {
			if r != ' ' && r != '·' {
				t.Fatal("unexpected bridge between paths", line)
			}
		}
	}
}

func TestAntimeridianFitAndChartLimits(t *testing.T) {
	cut := longitudeCut([]float64{179, -179})
	if math.Abs(unwrap(-179, cut)-unwrap(179, cut)) != 2 {
		t.Fatal("bad longitude fit")
	}
	for _, data := range [][]Datum{
		{{Label: "one", X: 4, Y: 3}},
		{{Label: "東京", X: 1, Y: 0}, {Label: "東京", X: 1, Y: 0}},
		{{Label: "negative", X: -math.MaxFloat64, Y: -math.MaxFloat64}, {Row: 1, Label: "positive", X: math.MaxFloat64, Y: math.MaxFloat64}},
	} {
		for _, lines := range [][]string{Bars(data, 0, 36, 12), Plot(data, 0, 36, 12, true, false), Plot(data, 0, 36, 12, false, true)} {
			if len(lines) != 12 {
				t.Fatal(lines)
			}
			for _, s := range lines {
				if lipgloss.Width(s) > 36 || strings.Contains(s, "NaN") {
					t.Fatalf("bad chart line %q", s)
				}
			}
		}
	}
	bars := Bars([]Datum{{Y: -1}, {Y: 1}}, 0, 48, 2)
	if !strings.Contains(bars[0], "█│") || !strings.Contains(bars[1], "│█") {
		t.Fatal("incorrect zero line", bars)
	}
}

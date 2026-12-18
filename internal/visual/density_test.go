package visual

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestDensePointPage(t *testing.T) {
	a, _ := Parse("POINT(-9.183 38.718)")
	b, _ := Parse("POINT(-9.184 38.719)")
	data := make([]Datum, 10000)
	for i := range data {
		data[i] = Datum{Shape: a, Label: "Acacia"}
	}
	data[0].Shape = b
	if DensePoints(data[:49]) || !DensePoints(data[:50]) {
		t.Fatal("wrong density threshold")
	}
	for _, width := range []int{36, 102} {
		rows := Map(data, 0, width, 27, Camera{Plain: true})
		screen := strings.Join(rows, "\n")
		for _, want := range []string{"10000 in view", "peak 9999/cell", "◆", "●"} {
			if !strings.Contains(screen, want) {
				t.Fatalf("missing %s at %d", want, width)
			}
		}
		if strings.Contains(screen, "Acacia") || lipgloss.Width(screen) != width {
			t.Fatal("label clutter or wrong width")
		}
		zoom := Map(data, 0, width, 27, Camera{Zoom: 5, Plain: true})
		if !strings.Contains(zoom[len(zoom)-1], "1 in view · peak 1/cell") {
			t.Fatal("off-screen points counted")
		}
	}
	data[1].Shape, _ = Parse("LINESTRING(0 0,1 1)")
	if DensePoints(data) {
		t.Fatal("mixed page lost linework")
	}
}

func TestDensityMultiPoint(t *testing.T) {
	s, _ := Parse("MULTIPOINT((0 0),(1 1),(1 1))")
	data := make([]Datum, 20)
	for i := range data {
		data[i].Shape = s
	}
	rows := Map(data, 0, 100, 30, Camera{})
	if !strings.Contains(rows[len(rows)-1], "60 in view · peak 40/cell") {
		t.Fatal("lost multipoint members", rows[len(rows)-1])
	}
}

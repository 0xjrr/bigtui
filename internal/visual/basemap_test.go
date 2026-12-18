package visual

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestWorldDataIntegrity(t *testing.T) {
	var features [10]int
	for data := worldData; len(data) > 0; {
		layer := data[0]
		size := binary.LittleEndian.Uint32(data[17:])
		b := data[21 : 21+size]
		data = data[21+size:]
		for len(b) > 0 {
			n := int(binary.LittleEndian.Uint16(b))
			b = b[2:]
			if n == 0 || (n == 1) != (layer == 9) {
				t.Fatal("invalid path length", layer, n)
			}
			var x, y int64
			for i := 0; i < n; i++ {
				dx, a := binary.Varint(b)
				dy, c := binary.Varint(b[a:])
				if a <= 0 || c <= 0 {
					t.Fatal("invalid coordinate encoding")
				}
				x += dx
				y += dy
				if x < -180001 || x > 180001 || y < -90001 || y > 90001 {
					t.Fatalf("invalid coordinates %d,%d in layer %d", x, y, layer)
				}
				b = b[a+c:]
			}
			if layer == 9 {
				b = b[2+int(b[1]):]
			}
			features[layer]++
		}
	}
	for i, n := range features {
		if n == 0 {
			t.Fatal("missing layer", i)
		}
	}
}

func TestBasemapDetailOverLondon(t *testing.T) {
	for _, tc := range []struct {
		span            float64
		level           detail
		present, absent []ink
	}{
		{180, overview, []ink{land, coast, frontier}, []ink{district, road, highway, province}},
		{40, countries, []ink{coast, frontier}, []ink{land, province, road}},
		{14, regions, []ink{coast, province, river}, []ink{district, highway, road}},
		{6, routes, []ink{province, highway}, []ink{district, road}},
		{3, districts, []ink{district, highway}, []ink{road}},
		{1, roads, []ink{district, highway, road, river}, nil},
	} {
		c := newCanvas(112, 32)
		scale := float64(c.h) / tc.span
		v := viewport{Point{-.1276, 51.5072}, scale * .62, scale, c.w, c.h}
		if tc.level == overview {
			v.center = Point{}
			v.sx = scale
		}
		if v.level() != tc.level {
			t.Fatal("incorrect level", v.level())
		}
		c.basemap(v)
		counts := map[ink]int{}
		for _, b := range c.cells {
			counts[b.color]++
		}
		for _, col := range tc.present {
			if counts[col] == 0 {
				t.Errorf("%s missing %v: %v", tc.level.name(), col, counts)
			}
		}
		for _, col := range tc.absent {
			if counts[col] != 0 {
				t.Errorf("%s unexpected %v", tc.level.name(), col)
			}
		}
	}
}

func TestWorldProjectionAndLayers(t *testing.T) {
	s, _ := Parse("POINT(-0.1276 51.5072)")
	data := []Datum{{Shape: s, Label: "Station"}}
	for _, zoom := range []int{0, 2, 4, 5, 6, 7, 9} {
		camera := Camera{World: true, Zoom: zoom}
		rows := Map(data, 0, 124, 34, camera)
		with := strings.Join(rows, "\n")
		camera.Plain = true
		without := strings.Join(Map(data, 0, 124, 34, camera), "\n")
		if !strings.Contains(with, "Local ·") || !strings.Contains(with, "Station") || !strings.Contains(without, "Basemap off") {
			t.Fatal("missing map metadata", zoom)
		}
		if strings.Index(with, "◆") < 0 || lipgloss.Width(with) != 124 || lipgloss.Height(with) != 34 {
			t.Fatal("lost selection or unexpected dimensions")
		}
		// The basemap and the result must agree on screen coordinates.
		scale := math.Min(247.0/360, 127.0/180) * math.Exp2(float64(zoom))
		if zoom > 0 {
			v := viewport{Point{-.1276, 51.5072}, scale * math.Cos(51.5072*math.Pi/180), scale, 248, 128}
			p := v.project(v.center)
			if !strings.Contains(rows[p.y/4+1], "◆") {
				t.Fatal("query moved off the basemap anchor")
			}
		}
	}
}

func TestClippedLines(t *testing.T) {
	c := newCanvas(40, 20)
	c.line(pixel{-100000000, 20}, pixel{100000000, 20}, stroke)
	for x := 0; x < c.w; x++ {
		if c.at(x, 20).color != stroke {
			t.Fatal("gap at", x)
		}
	}
	c.line(pixel{40, 100000000}, pixel{40, -100000000}, selectedStroke)
	for y := 0; y < c.h; y++ {
		if c.at(40, y).color != selectedStroke {
			t.Fatal("gap at", y)
		}
	}
}

func TestWorldSeamAndZoomLimits(t *testing.T) {
	shape, ok := Parse("POLYGON ((170 -20, -170 -20, -170 20, 170 20, 170 -20))")
	if !ok {
		t.Fatal("date line polygon")
	}
	c := newCanvas(180, 45)
	v := viewport{Point{}, 1, 1, 360, 180}
	rings := c.drawPath(v, shape.Parts[0].Paths[0], stroke, true, nil)
	c.polygon(rings, fill)
	if c.at(180, 90).color != grid || c.at(5, 89).color != fill || c.at(353, 89).color != fill {
		t.Fatal("expected a filled strip on either side of the date line")
	}
	data := []Datum{{Shape: shape}}
	var camera Camera
	for i := 0; i < 20; i++ {
		camera.ZoomBy(data, 0, 120, 32, -1)
	}
	if !strings.Contains(Map(data, 0, 120, 32, camera)[0], "Local · World") {
		t.Fatal("did not reach overview")
	}
	z := camera.Zoom
	camera.ZoomBy(data, 0, 120, 32, -1)
	if camera.Zoom != z {
		t.Fatal("zoomed beyond the world")
	}
	camera.ZoomBy(data, 0, 120, 32, 1)
	if camera.Zoom != z+1 {
		t.Fatal("unable to zoom back in")
	}
}

func TestMapRendersWithBlockCharacters(t *testing.T) {
	london, _ := Parse("POINT(-0.1276 51.5072)")
	data := []Datum{{Shape: london, Label: "London"}}
	for _, zoom := range []int{0, 2, 4, 5, 6, 7, 8} {
		camera := Camera{World: true, Zoom: zoom}
		screen := strings.Join(Map(data, 0, 124, 34, camera), "\n")
		// A terminal can show labels and the caption even if its font has
		// no glyphs for the map itself. Check the actual raster output.
		blocks := 0
		for _, r := range screen {
			if r >= 0x2800 && r <= 0x28ff {
				t.Fatalf("zoom %d requires a Braille font", zoom)
			}
			if r >= 0x2580 && r <= 0x259f {
				blocks++
			}
		}
		if blocks < 20 || !strings.Contains(screen, "◆") {
			t.Fatalf("zoom %d only drew %d map blocks", zoom, blocks)
		}
	}
}

func TestBlockQuadrants(t *testing.T) {
	for x, column := range bits {
		for y, bit := range column {
			want := [2][2]rune{{'▘', '▖'}, {'▝', '▗'}}[x][y/2]
			if got := blockGlyph(bit); got != want {
				t.Errorf("sample %d,%d drew %c, want %c", x, y, got, want)
			}
		}
	}
	for i := 1; i <= 255; i++ {
		r := blockGlyph(byte(i))
		if r == ' ' || lipgloss.Width(string(r)) != 1 {
			t.Fatalf("invalid glyph for %08b", i)
		}
	}
}

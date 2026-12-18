package visual

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Rasterize at 2 × 4 samples per terminal cell for square map pixels.
// Labels and point markers occupy whole cells.
type ink byte

const (
	grid ink = iota
	land
	district
	road
	river
	highway
	province
	frontier
	coast
	city
	fill
	stroke
	selectedFill
	selectedStroke
	point
	cluster
	hotspot
	activePoint
)

type cell struct {
	dots  byte
	color ink
	mark  string
}

type canvas struct {
	w, h  int
	cells []cell
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w * 2, h * 4, make([]cell, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if y%max(1, (h-1)/4) == 0 && x%max(1, (w-1)/6) == 0 {
				c.cells[y*w+x].mark = "·"
			}
		}
	}
	return c
}

func (c *canvas) at(x, y int) *cell {
	if x < 0 || x >= c.w || y < 0 || y >= c.h {
		return nil
	}
	return &c.cells[(y/4)*(c.w/2)+x/2]
}

var bits = [2][4]byte{{1, 2, 4, 64}, {8, 16, 32, 128}}

func (c *canvas) dot(x, y int, col ink) {
	b := c.at(x, y)
	if b == nil || b.color > col {
		return
	}
	if b.color != col && (b.color <= fill || b.color == selectedFill) {
		b.dots = 0
	}
	b.dots |= bits[x%2][y%4]
	b.color = col
	b.mark = ""
}

type pixel struct{ x, y int }

func (c *canvas) line(a, b pixel, col ink) {
	if max(a.x, b.x) < 0 || min(a.x, b.x) >= c.w || max(a.y, b.y) < 0 || min(a.y, b.y) >= c.h {
		return
	}
	dx, dy := b.x-a.x, b.y-a.y
	// Clip the dominant axis before rasterization. A continent-spanning edge
	// can otherwise cost millions of steps at local zoom.
	start, delta, limit := a.x, dx, c.w
	if math.Abs(float64(dy)) > math.Abs(float64(dx)) {
		start, delta, limit = a.y, dy, c.h
	}
	if delta == 0 {
		c.dot(a.x, a.y, col)
		return
	}
	steps := int(math.Abs(float64(delta)))
	first, last := -start, limit-1-start
	if delta < 0 {
		first, last = -last, -first
	}
	for i := max(0, first); i <= min(steps, last); i++ {
		f := float64(i) / float64(steps)
		x, y := a.x+int(math.Round(f*float64(dx))), a.y+int(math.Round(f*float64(dy)))
		if col != district || (x+y*2)%4 < 2 {
			c.dot(x, y, col)
		}
	}
}

// Split edges at the meridian opposite the view center. Close each polygon
// fragment along that seam so a date-line crossing cannot fill the whole map.
func (c *canvas) drawPath(v viewport, path []Point, col ink, polygon bool, rings [][]pixel) [][]pixel {
	var fragments [][]pixel
	var prev Point
	var last pixel
	var line []pixel
	for i, p := range path {
		p.X = v.center.X + math.Remainder(p.X-v.center.X, 360)
		next := v.project(p)
		if i > 0 {
			if math.Abs(p.X-prev.X) > 180 {
				side := math.Copysign(180, prev.X-p.X)
				seam := v.center.X + side
				y := prev.Y + (p.Y-prev.Y)*(seam-prev.X)/(p.X+2*side-prev.X)
				end := v.project(Point{seam, y})
				c.line(last, end, col)
				last = v.project(Point{v.center.X - side, y})
				if polygon {
					fragments = append(fragments, append(line, end))
					line = []pixel{last}
				}
			}
			c.line(last, next, col)
		}
		if polygon {
			line = append(line, next)
		}
		prev, last = p, next
	}
	if !polygon {
		return rings
	}
	if len(fragments) == 0 {
		return append(rings, line)
	}
	fragments[0] = append(line, fragments[0]...)
	for _, f := range fragments {
		rings = append(rings, append(f, f[0]))
	}
	return rings
}

// Scan each row across all rings together. Even-odd crossings naturally
// exclude holes regardless of their winding order.
func (c *canvas) polygon(rings [][]pixel, col ink) {
	crosses := make([]int, 0)
	for y := 1; y < c.h; y += 2 {
		crosses = crosses[:0]
		for _, ring := range rings {
			for i := 1; i < len(ring); i++ {
				a, b := ring[i-1], ring[i]
				if (a.y > y) != (b.y > y) {
					crosses = append(crosses, a.x+(y-a.y)*(b.x-a.x)/(b.y-a.y))
				}
			}
		}
		sort.Ints(crosses)
		for i := 1; i < len(crosses); i += 2 {
			for x := max(0, crosses[i-1]); x < min(c.w, crosses[i]); x++ {
				if col == land || x%4 == y%4 {
					c.dot(x, y, col)
				}
			}
		}
	}
}

func (c *canvas) marker(p pixel, active bool) {
	b := c.at(p.x, p.y)
	if b == nil {
		return
	}
	if active {
		*b = cell{color: activePoint, mark: "◆"}
	} else if b.color != activePoint {
		*b = cell{color: point, mark: "●"}
	}
}

func (c *canvas) label(p pixel, name string, active bool) {
	if c.at(p.x, p.y) == nil {
		return
	}
	name = ansi.Truncate(name, 16, "…")
	n := lipgloss.Width(name)
	if n == 0 {
		return
	}
	for _, offset := range [][2]int{{2, 0}, {-n - 1, 0}, {-n / 2, -1}, {-n / 2, 1}} {
		x, y := p.x/2+offset[0], p.y/4+offset[1]
		if x < 0 || x+n > c.w/2 || y < 0 || y >= c.h/4 {
			continue
		}
		cells := c.cells[y*(c.w/2)+x:][:n]
		clear := true
		for _, b := range cells {
			if b.color >= point || b.color == stroke || b.color == selectedStroke {
				clear = false
				break
			}
		}
		if !clear {
			continue
		}
		col := point
		if active {
			col = activePoint
		}
		for i := range cells {
			cells[i] = cell{color: col} // covered by the label starting at cells[0]
		}
		cells[0].mark = name
		return
	}
}

// Many terminal fonts, including DejaVu Sans Mono, lack Braille glyphs.
// Combine each pair of vertical samples into a Unicode block quadrant.
// The index bits are top left, top right, bottom left, bottom right.
func blockGlyph(dots byte) rune {
	var mask byte
	if dots&(bits[0][0]|bits[0][1]) != 0 {
		mask |= 1
	}
	if dots&(bits[1][0]|bits[1][1]) != 0 {
		mask |= 2
	}
	if dots&(bits[0][2]|bits[0][3]) != 0 {
		mask |= 4
	}
	if dots&(bits[1][2]|bits[1][3]) != 0 {
		mask |= 8
	}
	return [...]rune{' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛', '▗', '▚', '▐', '▜', '▄', '▙', '▟', '█'}[mask]
}

func (c *canvas) render() []string {
	styles := mapStyles()
	shadeLand := theme.Monochrome() || styles[land].GetForeground() == (lipgloss.NoColor{})
	rows := make([]string, c.h/4)
	for y := range rows {
		var line, run strings.Builder
		color := grid
		flush := func() {
			if run.Len() > 0 {
				line.WriteString(styles[color].Render(run.String()))
				run.Reset()
			}
		}
		for _, b := range c.cells[y*c.w/2 : (y+1)*c.w/2] {
			if b.color != color {
				flush()
				color = b.color
			}
			switch {
			case b.color == city || b.color >= point || b.mark != "":
				run.WriteString(b.mark)
			case b.color == district:
				run.WriteRune('┄')
			case b.color == land && shadeLand:
				run.WriteRune('░')
			case b.dots > 0:
				run.WriteRune(blockGlyph(b.dots))
			default:
				run.WriteByte(' ')
			}
		}
		flush()
		rows[y] = line.String()
	}
	return rows
}

func coordinate(v float64, x bool, precision int) string {
	dirs := "NS"
	if x {
		v = math.Remainder(v, 360)
		dirs = "EW"
	}
	if v < 0 {
		dirs = dirs[1:]
	}
	return fmt.Sprintf("%.*f°%c", precision, math.Abs(v), dirs[0])
}

func ends(a, b string, width int) string {
	a = ansi.Truncate(a, width/2-1, "…")
	b = ansi.Truncate(b, width/2-1, "…")
	return theme.Dim(a + strings.Repeat(" ", max(1, width-lipgloss.Width(a+b))) + b)
}

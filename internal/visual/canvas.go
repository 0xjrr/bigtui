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

// A Braille cell contains a 2 by 4 dot grid. Keep shape boundaries at
// sub-cell resolution while text labels and point markers occupy whole cells.
type ink byte

const (
	grid ink = iota
	fill
	stroke
	selectedFill
	selectedStroke
	point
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
	if b.color != col && (b.color == fill || b.color == selectedFill) {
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
	steps := max(1, int(math.Abs(float64(dx))), int(math.Abs(float64(dy))))
	for i := 0; i <= steps; i++ {
		c.dot(a.x+int(math.Round(float64(i*dx)/float64(steps))), a.y+int(math.Round(float64(i*dy)/float64(steps))), col)
	}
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
				if x%4 == y%4 {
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

func (c *canvas) render() []string {
	styles := []lipgloss.Style{
		lipgloss.NewStyle().Foreground(theme.Current.Border),
		lipgloss.NewStyle().Foreground(theme.Current.Literal).Faint(true),
		lipgloss.NewStyle().Foreground(theme.Current.Literal),
		lipgloss.NewStyle().Foreground(theme.Current.Accent).Faint(true),
		lipgloss.NewStyle().Foreground(theme.Current.Accent).Bold(true),
		lipgloss.NewStyle().Foreground(theme.Current.Keyword).Bold(true),
		lipgloss.NewStyle().Foreground(theme.Current.Accent).Bold(true),
	}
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
			case b.color >= point || b.mark != "":
				run.WriteString(b.mark)
			case b.dots > 0:
				run.WriteRune(0x2800 + rune(b.dots))
			default:
				run.WriteByte(' ')
			}
		}
		flush()
		rows[y] = line.String()
	}
	return rows
}

func coordinate(v float64, x bool) string {
	dirs := "NS"
	if x {
		v = math.Remainder(v, 360)
		dirs = "EW"
	}
	if v < 0 {
		dirs = dirs[1:]
	}
	return fmt.Sprintf("%.3f°%c", math.Abs(v), dirs[0])
}

func ends(a, b string, width int) string {
	a = ansi.Truncate(a, width/2-1, "…")
	b = ansi.Truncate(b, width/2-1, "…")
	return theme.Dim(a + strings.Repeat(" ", max(1, width-lipgloss.Width(a+b))) + b)
}

package visual

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/0xjrr/bigtui/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type Datum struct {
	Row   int
	Label string
	X, Y  float64
	Shape Shape
}

func Map(data []Datum, selected, width, height, zoom int, solo bool) []string {
	if solo {
		data = data[selected : selected+1]
		selected = 0
	}
	var xs []float64
	south, north := 90.0, -90.0
	for _, d := range data {
		for _, part := range d.Shape.Parts {
			for _, path := range part.Paths {
				for _, p := range path {
					xs = append(xs, p.X)
					south, north = min(south, p.Y), max(north, p.Y)
				}
			}
		}
	}
	if len(xs) == 0 {
		return nil
	}
	cut := longitudeCut(xs)
	west, east := cut, cut
	for _, x := range xs {
		east = max(east, unwrap(x, cut))
	}
	c := newCanvas(width, height-2)
	// Equirectangular projection with local longitude scale and approximately
	// square Braille dots. Avoid singular scales at high latitudes.
	mid := Point{(west + east) / 2, (north + south) / 2}
	ratio := max(.01, math.Cos(mid.Y*math.Pi/180))
	span := max((east-west)*ratio/float64(c.w-1), (north-south)/float64(c.h-1))
	if span < 1e-14 {
		span = .02 / float64(c.h)
	}
	scale := .82 * math.Exp2(float64(zoom)) / span
	if zoom > 0 {
		anchor := data[selected].Shape.Parts[0].Paths[0][0]
		mid = Point{unwrap(anchor.X, cut), anchor.Y}
	}
	project := func(p Point) pixel {
		x := (unwrap(p.X, cut) - mid.X) * ratio * scale
		y := (mid.Y - p.Y) * scale
		return pixel{int(math.Round(float64(c.w-1)/2 + x)), int(math.Round(float64(c.h-1)/2 + y))}
	}
	anchors := make([]pixel, len(data))
	for i, d := range data {
		edge, interior := stroke, fill
		if i == selected {
			edge, interior = selectedStroke, selectedFill
		}
		for _, part := range d.Shape.Parts {
			var rings [][]pixel
			for _, path := range part.Paths {
				if len(path) == 1 {
					c.marker(project(path[0]), i == selected)
					continue
				}
				ring := make([]pixel, len(path))
				for j, p := range path {
					ring[j] = project(p)
					if j > 0 && math.Abs(unwrap(path[j-1].X, cut)-unwrap(p.X, cut)) <= 180 {
						c.line(ring[j-1], ring[j], edge)
					}
				}
				if part.Polygon {
					rings = append(rings, ring)
				}
			}
			if part.Polygon {
				c.polygon(rings, interior)
			}
		}
		anchors[i] = project(d.Shape.Parts[0].Paths[0][0])
	}
	c.marker(anchors[selected], true)
	for i := range data {
		j := (selected + i) % len(data)
		c.label(anchors[j], data[j].Label, j == selected)
	}
	west, east = mid.X-float64(c.w-1)/2/scale/ratio, mid.X+float64(c.w-1)/2/scale/ratio
	top := coordinate(min(90, mid.Y+float64(c.h-1)/2/scale), false) + "  ↑"
	bottom := coordinate(max(-90, mid.Y-float64(c.h-1)/2/scale), false)
	rows := []string{ends(coordinate(west, true), top, width)}
	rows = append(rows, c.render()...)
	return append(rows, ends(bottom, coordinate(east, true), width))
}

func Number(n float64) string {
	label := strconv.FormatFloat(n, 'g', 6, 64)
	if len(label) > 11 {
		return strconv.FormatFloat(n, 'g', 4, 64)
	}
	return label
}

// Scale before subtracting so values near opposite float64 limits still fit.
func fraction(v, lo, hi float64) float64 {
	if lo == hi {
		return .5
	}
	if lo < 0 && hi > 0 {
		scale := max(-lo, hi)
		return (v/scale - lo/scale) / (hi/scale - lo/scale)
	}
	return (v - lo) / (hi - lo)
}

func rangeY(data []Datum) (float64, float64) {
	lo, hi := data[0].Y, data[0].Y
	for _, d := range data {
		lo, hi = min(lo, d.Y), max(hi, d.Y)
	}
	return lo, hi
}

func Plot(data []Datum, selected, width, height int, line, numericX bool) []string {
	xmin, xmax := data[0].X, data[0].X
	for _, d := range data {
		xmin, xmax = min(xmin, d.X), max(xmax, d.X)
	}
	ymin, ymax := rangeY(data)
	c := newCanvas(width-13, height-2)
	var prev pixel
	for i, d := range data {
		p := pixel{int(math.Round(fraction(d.X, xmin, xmax) * float64(c.w-1))), int(math.Round((1 - fraction(d.Y, ymin, ymax)) * float64(c.h-1)))}
		if line && i > 0 && d.Row == data[i-1].Row+1 {
			c.line(prev, p, stroke)
		}
		c.marker(p, i == selected)
		prev = p
	}
	rows := c.render()
	for i, row := range rows {
		label := ""
		if ymin == ymax && i == len(rows)/2 || i == 0 && ymin != ymax {
			label = Number(ymax)
		} else if i == len(rows)-1 && ymin != ymax {
			label = Number(ymin)
		} else if i == len(rows)/2 && ymin != ymax {
			t := float64(i) / float64(len(rows)-1)
			label = Number(ymax*(1-t) + ymin*t)
		}
		rows[i] = theme.Dim(fmt.Sprintf("%11s │", label)) + row
	}
	rows = append(rows, theme.Dim(strings.Repeat(" ", 12)+"╰"+strings.Repeat("─", width-13)))
	left, right := Number(xmin), Number(xmax)
	if !numericX {
		left, right = data[0].Label, data[len(data)-1].Label
		if len(data) > 1 && (width-13)/len(data) >= 6 {
			return append(rows, strings.Repeat(" ", 13)+categories(data, width-13, xmin, xmax))
		}
	}
	if xmax == xmin {
		label := ansi.Truncate(left, width-13, "…")
		return append(rows, strings.Repeat(" ", 13+(width-13-lipgloss.Width(label))/2)+theme.Dim(label))
	}
	return append(rows, strings.Repeat(" ", 13)+ends(left, right, width-13))
}

// Space categorical ticks at the same X positions as the points.
func categories(data []Datum, width int, lo, hi float64) string {
	var labels strings.Builder
	used := 0
	for i, d := range data {
		text := ansi.Truncate(d.Label, min(16, width/len(data)-1), "…")
		size := lipgloss.Width(text)
		x := int(math.Round(fraction(d.X, lo, hi) * float64(width-1)))
		left := max(0, min(width-size, x-size/2))
		if i > 0 && (left <= used || i < len(data)-1 && left+size >= width-width/len(data)) {
			continue
		}
		labels.WriteString(strings.Repeat(" ", left-used))
		labels.WriteString(text)
		used = left + size
	}
	return theme.Dim(labels.String())
}

func Bars(data []Datum, selected, width, height int) []string {
	low, high := rangeY(data)
	low, high = min(0, low), max(0, high)
	labelW := min(22, width/3)
	values := width - labelW - 17
	zero := int(math.Round(fraction(0, low, high) * float64(values-1)))
	step := min(3, max(1, height/len(data)))
	visible := min(len(data), height/step)
	start := max(0, min(selected-visible/2, len(data)-visible))
	rows := make([]string, height)
	for j, d := range data[start : start+visible] {
		end := int(math.Round(fraction(d.Y, low, high) * float64(values-1)))
		bars := []rune(strings.Repeat(" ", values))
		bars[zero] = '│'
		for x := min(zero, end); x <= max(zero, end); x++ {
			if x != zero {
				bars[x] = '█'
			}
		}
		if d.Y != 0 && end == zero {
			bars[zero] = '▏'
		}
		label := ansi.Truncate(d.Label, labelW, "…")
		label += strings.Repeat(" ", labelW-lipgloss.Width(label))
		text := fmt.Sprintf("%s %s %12s", label, string(bars), Number(d.Y))
		y := (height-visible*step)/2 + j*step + step/2
		if start+j == selected {
			rows[y] = theme.Selected("▸ " + text)
		} else {
			rows[y] = "  " + theme.Bright(label) + " " + lipgloss.NewStyle().Foreground(theme.Current.Keyword).Render(string(bars)) + theme.Dim(fmt.Sprintf(" %12s", Number(d.Y)))
		}
	}
	return rows
}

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

func fitMap(data []Datum, w, h int, world bool) (viewport, float64) {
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
		return viewport{}, 0
	}
	cut := longitudeCut(xs)
	west, east := cut, cut
	for _, x := range xs {
		east = max(east, unwrap(x, cut))
	}
	// Equirectangular projection with local longitude scale and approximately
	// square samples. Avoid singular scales at high latitudes.
	mid := Point{(west + east) / 2, (north + south) / 2}
	ratio := max(.01, math.Cos(mid.Y*math.Pi/180))
	span := max((east-west)*ratio/float64(w-1), (north-south)/float64(h-1))
	if span < 1e-14 {
		span = 1 / float64(h)
	}
	worldScale := min(float64(w-1)/360, float64(h-1)/180)
	base := .82 / span
	if world || base <= worldScale {
		base = worldScale
		mid = Point{}
		ratio = 1
	}
	return viewport{mid, base * ratio, base, w, h}, worldScale
}

const maxScale = 1e6

// ZoomBy stops at the world extent so the next zoom-in always takes effect.
func (camera *Camera) ZoomBy(data []Datum, selected, width, height, delta int) {
	if len(data) == 0 || width < 2 || height < 3 {
		return
	}
	if camera.Solo {
		data = data[selected : selected+1]
	}
	fit, worldScale := fitMap(data, width*2, (height-2)*4, camera.World)
	if fit.sy == 0 {
		return
	}
	lo := int(math.Floor(math.Log2(worldScale / fit.sy)))
	hi := max(0, min(11, int(math.Ceil(math.Log2(maxScale/fit.sy)))))
	z := max(lo, min(hi, camera.Zoom+delta))
	if z == lo || camera.Zoom <= lo {
		camera.PanX, camera.PanY = 0, 0
	} else {
		// Preserve the geographic offset when zooming a panned view.
		factor := math.Exp2(float64(z - camera.Zoom))
		camera.PanX *= factor
		camera.PanY *= factor
	}
	camera.Zoom = z
}

func Map(data []Datum, selected, width, height int, camera Camera) []string {
	if camera.Solo {
		data = data[selected : selected+1]
		selected = 0
	}
	c := newCanvas(width, height-2)
	fit, worldScale := fitMap(data, c.w, c.h, camera.World)
	if fit.sy == 0 {
		return nil
	}
	mid, ratio := fit.center, fit.sx/fit.sy
	scale := min(maxScale, max(worldScale, fit.sy*math.Exp2(float64(camera.Zoom))))
	if scale <= worldScale {
		mid = Point{}
		ratio = 1
	} else if camera.Zoom > 0 {
		anchor := data[selected].Shape.Parts[0].Paths[0][0]
		mid = Point{anchor.X, anchor.Y}
		ratio = max(.01, math.Cos(mid.Y*math.Pi/180))
	}
	mid.X = math.Remainder(mid.X+camera.PanX*float64(c.w)/(scale*ratio), 360)
	mid.Y = max(-90, min(90, mid.Y+camera.PanY*float64(c.h)/scale))
	if float64(c.w-1)/(scale*ratio) >= 360 {
		mid.X = 0
	}
	if float64(c.h-1)/scale >= 180 {
		mid.Y = 0
	}
	view := viewport{mid, scale * ratio, scale, c.w, c.h}
	var places []place
	if !camera.Plain {
		places = c.basemap(view)
	}
	project := func(p Point) pixel {
		p.X = mid.X + math.Remainder(p.X-mid.X, 360)
		return view.project(p)
	}
	var summary string
	if DensePoints(data) {
		summary = c.density(data, selected, project, view)
	} else {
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
					rings = c.drawPath(view, path, edge, part.Polygon, rings)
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
	}
	c.cities(places)
	half := min(180.0, float64(c.w-1)/2/view.sx)
	west, east := mid.X-half, mid.X+half
	precision := 3
	if float64(c.h)/scale < .01 {
		precision = 6
	}
	top := coordinate(min(90, mid.Y+float64(c.h-1)/2/scale), false, precision) + "  ↑"
	bottom := coordinate(max(-90, mid.Y-float64(c.h-1)/2/scale), false, precision)
	caption := "Basemap off"
	if !camera.Plain {
		caption = "Local · " + view.level().name()
	}
	left := coordinate(west, true, precision)
	gap := width - lipgloss.Width(left+top+caption)
	first := ends(left, top, width)
	if gap >= 2 {
		first = theme.Dim(left + strings.Repeat(" ", gap/2) + caption + strings.Repeat(" ", gap-gap/2) + top)
	}
	rows := append([]string{first}, c.render()...)
	right := coordinate(east, true, precision)
	if gap := width - lipgloss.Width(bottom+summary+right); summary != "" && gap >= 2 {
		return append(rows, theme.Dim(bottom+strings.Repeat(" ", gap/2)+summary+strings.Repeat(" ", gap-gap/2)+right))
	}
	if summary != "" {
		return append(rows, theme.Dim(ansi.Truncate(summary, width, "…")))
	}
	return append(rows, ends(bottom, right, width))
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

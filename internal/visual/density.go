package visual

import "fmt"

// DensePoints limits aggregation to point-only pages. Mixed geometries
// retain their linework, polygon holes and row labels.
func DensePoints(data []Datum) bool {
	n := 0
	for _, d := range data {
		if d.Shape.Kind != "Point" && d.Shape.Kind != "MultiPoint" {
			return false
		}
		n += len(d.Shape.Parts)
	}
	return n >= 50
}

func DensityLegend() string {
	styles := mapStyles()
	return styles[point].Render("·") + " 1  " + styles[cluster].Render("•") + " 2–4  " + styles[hotspot].Render("●") + " 5+"
}

func (c *canvas) density(data []Datum, selected int, project func(Point) pixel, v viewport) string {
	counts := make([]int, len(c.cells))
	visible, peak := 0, 0
	// Empty grid dots would look like single observations.
	for i, b := range c.cells {
		if b.color == grid {
			c.cells[i].mark = ""
		}
	}
	for _, d := range data {
		for _, part := range d.Shape.Parts {
			p := project(part.Paths[0][0])
			if c.at(p.x, p.y) == nil {
				continue
			}
			i := p.y/4*(c.w/2) + p.x/2
			counts[i]++
			visible++
			peak = max(peak, counts[i])
		}
	}
	for i, n := range counts {
		switch {
		case n >= 5:
			c.cells[i] = cell{color: hotspot, mark: "●"}
		case n >= 2:
			c.cells[i] = cell{color: cluster, mark: "•"}
		case n == 1:
			c.cells[i] = cell{color: point, mark: "·"}
		}
	}
	c.marker(project(data[selected].Shape.Parts[0].Paths[0][0]), true)
	// Local equirectangular projection compensates for latitude on X.
	metres := float64(c.w-1) / v.sy * 111195
	span := fmt.Sprintf("%.0f m", metres)
	if metres >= 1000 {
		span = fmt.Sprintf("%.1f km", metres/1000)
	}
	return fmt.Sprintf("%d in view · peak %d/cell · ~%s wide", visible, peak, span)
}

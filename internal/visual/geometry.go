// Package visual renders local result-page previews in terminal cells.
package visual

import (
	"math"
	"sort"
	"strings"

	"github.com/peterstace/simplefeatures/geom"
)

type Point struct{ X, Y float64 }

// Each polygon owns its exterior and interior rings. Never connect distinct
// components of a multi-geometry or fill one component's holes with another.
type Part struct {
	Paths   [][]Point
	Polygon bool
}

type Shape struct {
	Kind  string
	Parts []Part
}

func Parse(s string) (Shape, bool) {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 4<<20 {
		return Shape{}, false
	}
	var g geom.Geometry
	var err error
	// Planar topology checks can reject valid spherical geographies at the
	// antimeridian. Check the parsed paths and coordinates directly instead.
	if s[0] == '{' {
		g, err = geom.UnmarshalGeoJSON([]byte(s), geom.NoValidate{})
	} else {
		g, err = geom.UnmarshalWKT(s, geom.NoValidate{})
	}
	if err != nil || g.IsEmpty() {
		return Shape{}, false
	}
	shape := Shape{Kind: g.Type().String()}
	for _, piece := range g.Dump() {
		if piece.IsEmpty() {
			continue
		}
		polygon, isPolygon := piece.AsPolygon()
		part := Part{Polygon: isPolygon}
		var seqs []geom.Sequence
		if isPolygon {
			seqs = append(seqs, polygon.ExteriorRing().Coordinates())
			for i := 0; i < polygon.NumInteriorRings(); i++ {
				seqs = append(seqs, polygon.InteriorRingN(i).Coordinates())
			}
		} else {
			seqs = []geom.Sequence{piece.DumpCoordinates()}
		}
		for _, seq := range seqs {
			n := seq.Length()
			if n == 0 || isPolygon && (n < 4 || seq.GetXY(0) != seq.GetXY(n-1)) || piece.IsLineString() && n < 2 {
				return Shape{}, false
			}
			path := make([]Point, n)
			for i := range path {
				p := seq.GetXY(i)
				if !finite(p.X) || !finite(p.Y) || math.Abs(p.Y) > 90 {
					return Shape{}, false
				}
				path[i] = Point{math.Remainder(p.X, 360), p.Y}
			}
			part.Paths = append(part.Paths, path)
		}
		shape.Parts = append(shape.Parts, part)
	}
	return shape, len(shape.Parts) > 0
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Cut the longitude circle at the widest empty gap. Nearby points on either
// side of ±180° should appear next to each other.
func longitudeCut(xs []float64) float64 {
	sort.Float64s(xs)
	gap, cut := 360+xs[0]-xs[len(xs)-1], xs[0]
	for i := 1; i < len(xs); i++ {
		if d := xs[i] - xs[i-1]; d > gap {
			gap, cut = d, xs[i]
		}
	}
	return cut
}

func unwrap(x, cut float64) float64 {
	if x < cut {
		return x + 360
	}
	return x
}

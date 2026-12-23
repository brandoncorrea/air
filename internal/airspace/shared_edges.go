package airspace

import (
	"cmp"
	"math"
	"slices"

	"github.com/peterstace/simplefeatures/geom"
)

// sharingCornersWith moves each corner that is one of other's but for rounding onto it. A cut's
// calculated corner can be a hair from the one that the next part publishes there.
func (b LateralBoundary) sharingCornersWith(other LateralBoundary) LateralBoundary {
	corners := other.cornersFromTheWest()
	return LateralBoundary{polygons: b.polygons.TransformXY(func(at geom.XY) geom.XY {
		for _, corner := range between(at.X, at.X, corners) {
			if isOnlyRounding(corner.Sub(at).Length()) {
				return corner
			}
		}
		return at
	})}
}

// alignedWith puts into the boundary's edges the corners of other that lie along them. Rounding
// to float64s leaves a corner published on a slanted edge a hair off it, and an overlay makes
// needles of such edges, or gets them wrong.
func (b LateralBoundary) alignedWith(other LateralBoundary) (geom.Geometry, error) {
	corners := other.cornersFromTheWest()

	polygons := b.Polygons()
	for _, polygon := range polygons {
		for i, ring := range polygon {
			polygon[i] = ring.through(corners)
		}
	}
	aligned := toMultiPolygon(polygons)
	return aligned.AsGeometry(), checkInside(aligned)
}

func (b LateralBoundary) cornersFromTheWest() []geom.XY {
	coordinates := b.polygons.DumpCoordinates()
	corners := make([]geom.XY, coordinates.Length())
	for i := range corners {
		corners[i] = coordinates.GetXY(i)
	}
	slices.SortFunc(corners, func(a, b geom.XY) int { return cmp.Compare(a.X, b.X) })
	return corners
}

func (r LinearRing) through(cornersFromTheWest []geom.XY) LinearRing {
	through := LinearRing{r[0]}
	for i, to := range r[1:] {
		for _, corner := range cornersAlong(toXY(r[i].point()), toXY(to.point()), cornersFromTheWest) {
			through = append(through, fromXY(corner))
		}
		through = append(through, to)
	}
	return through
}

// cornersAlong finds the corners past an edge's start, in order, that lie on it but for rounding.
func cornersAlong(from, to geom.XY, cornersFromTheWest []geom.XY) []geom.XY {
	edge := to.Sub(from)
	progress := func(corner geom.XY) float64 {
		return corner.Sub(from).Dot(edge) / edge.Dot(edge)
	}

	var along []geom.XY
	for _, corner := range between(from.X, to.X, cornersFromTheWest) {
		isBeside := math.Ceil(progress(corner)) == 1 // past the start, up to the end
		offEdge := edge.Cross(corner.Sub(from)) / edge.Length()
		if isBeside && isOnlyRounding(offEdge) {
			along = append(along, corner)
		}
	}
	slices.SortFunc(along, func(a, b geom.XY) int { return cmp.Compare(progress(a), progress(b)) })
	return along
}

// between allows for rounding, which can put a corner of a north-south edge to either side of it.
func between(x1, x2 float64, cornersFromTheWest []geom.XY) []geom.XY {
	firstPast := func(x float64) int {
		i, _ := slices.BinarySearchFunc(cornersFromTheWest, x,
			func(corner geom.XY, x float64) int { return cmp.Compare(corner.X, x) })
		return i
	}
	west, east := min(x1, x2)-minMeanRingWidthDegrees, max(x1, x2)+minMeanRingWidthDegrees
	return cornersFromTheWest[firstPast(west):firstPast(east)]
}

func isOnlyRounding(degrees float64) bool {
	return math.Round(degrees/minMeanRingWidthDegrees) == 0
}

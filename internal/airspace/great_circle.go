package airspace

import (
	"errors"
	"math"

	"github.com/peterstace/simplefeatures/geom"

	"bwawan.com/air/internal/geodesic"
)

type greatCircle struct {
	from, to        geodesic.Point
	azimuth, meters float64
}

func newGreatCircle(from, to geodesic.Point) (greatCircle, error) {
	if min(from.Latitude, to.Latitude) < 0 && max(from.Latitude, to.Latitude) > 0 {
		// Its bend changes sides there.
		return greatCircle{}, errors.New("crosses the equator")
	}

	azimuth, meters, err := geodesic.Between(from, to)
	if err != nil {
		return greatCircle{}, err
	}
	edge := greatCircle{from: from, to: to, azimuth: azimuth, meters: meters}
	return edge, checkLatitude(edge.highestLatitude())
}

func (g greatCircle) path(alongside func(curve) []geom.XY) []geom.XY {
	return alongside(g.curve())
}

func (g greatCircle) throughCorners() []geom.XY { return g.curve().chords() }

func (g greatCircle) curve() curve {
	segments := g.segments()
	points := make(curve, segments+1)
	for i := range points {
		points[i] = newCurvePoint(
			geodesic.Travel(g.from, g.azimuth, g.meters*float64(i)/float64(segments)))
	}
	points[0].at = toXY(g.from) // corners stay exact
	points[segments].at = toXY(g.to)
	return points
}

func (g greatCircle) segments() int {
	return segmentCount(g.meters, 0, g.highestLatitude())
}

// highestLatitude allows for going toward the pole from the nearer end, half the edge at most.
func (g greatCircle) highestLatitude() float64 {
	nearest := max(math.Abs(g.from.Latitude), math.Abs(g.to.Latitude))
	return highestLatitude(nearest, g.meters/2)
}

// unwrapped turns a longitude by whole turns until it is the nearest to another's.
func unwrapped(p, toward geodesic.Point) geodesic.Point {
	p.Longitude += 360 * math.Round((toward.Longitude-p.Longitude)/360)
	return p
}

package airspace

import (
	"fmt"
	"math"

	"github.com/peterstace/simplefeatures/geom"

	"bwawan.com/air/internal/geodesic"
)

// maxDeviationMeters is the farthest a densified curve strays from the true one.
const maxDeviationMeters = 0.5

// minEarthRadiusMeters is WGS 84's smallest radius of curvature, along a meridian at the
// equator, so an angle found with it is never too small.
const minEarthRadiusMeters = 6_335_439.0

// maxCurveLatitude keeps curves from a pole, where meridians meet and a ring round it has no
// inside on GeoJSON's plane.
const maxCurveLatitude = 85

// curve is a line on the earth, as points along it. It bends one way only, on GeoJSON's
// plane of longitude and latitude, so its chords lie on one side of it and its tangents on
// the other.
type curve []curvePoint

type curvePoint struct {
	at        geom.XY // its longitude may lie past ±180°, to keep the curve in one piece
	direction geom.XY // a unit vector along the curve, either way as long as all agree
}

func newCurvePoint(at geodesic.Point, azimuth float64) curvePoint {
	east, north := at.Direction(azimuth)
	return curvePoint{
		at:        toXY(at),
		direction: geom.XY{X: east, Y: north}.Unit(),
	}
}

func toXY(p geodesic.Point) geom.XY { return geom.XY{X: p.Longitude, Y: p.Latitude} }

// keepingLeft is the path that touches the curve and never lies to its right.
func (c curve) keepingLeft() []geom.XY {
	if c.bendsLeft() {
		return c.chords()
	}
	return c.tangents()
}

// keepingRight is the path that touches the curve and never lies to its left.
func (c curve) keepingRight() []geom.XY {
	if c.bendsLeft() {
		return c.tangents()
	}
	return c.chords()
}

func (c curve) bendsLeft() bool {
	return c[0].direction.Cross(c[1].direction) > 0
}

// chords is the path through the curve's points, on the inside of its bend.
func (c curve) chords() []geom.XY {
	path := make([]geom.XY, len(c))
	for i, point := range c {
		path[i] = point.at
	}
	return path
}

// tangents is the path along the tangents at the curve's points, on the outside of its bend.
func (c curve) tangents() []geom.XY {
	path := []geom.XY{c[0].at}
	for i, point := range c[1:] {
		path = append(path, c[i].tangentsMeet(point))
	}
	return append(path, c[len(c)-1].at)
}

// straightRadians is a turn too slight to matter: over 90° it bows about 0.1 mm. It
// is still far above the rounding in a direction.
const straightRadians = 1e-10

// tangentsMeet halfway along a segment too straight for its tangents to meet anywhere certain.
func (p curvePoint) tangentsMeet(next curvePoint) geom.XY {
	between := next.at.Sub(p.at)
	turn := p.direction.Cross(next.direction)
	if math.Round(turn/straightRadians) == 0 {
		return p.at.Midpoint(next.at)
	}
	return p.at.Add(p.direction.Scale(between.Cross(next.direction) / turn))
}

func polygonWithin(path []geom.XY) geom.Polygon {
	var coordinates []float64
	for _, corner := range path {
		coordinates = append(coordinates, corner.X, corner.Y)
	}
	return geom.NewSingleRingPolygonXY(coordinates...)
}

// highestLatitude is the farthest from the equator that a curve starting at a latitude could
// be, by going straight for the nearer pole.
func highestLatitude(from, meters float64) float64 {
	return math.Abs(from) + meters/minEarthRadiusMeters*180/math.Pi
}

func checkLatitude(highest float64) error {
	if rounded := math.Round(highest*100) / 100; rounded > maxCurveLatitude {
		return fmt.Errorf(
			"could reach %v° of latitude, over the maximum of %d°", rounded, maxCurveLatitude)
	}
	return nil
}

// segmentCount is how many pieces to cut a curve into so that each piece's chord, and the
// tangents at its ends, stay within maxDeviationMeters of it. The bend is the curve's own on the
// earth, in radians per meter.
func segmentCount(meters, bend, highestLatitude float64) int {
	mostBend := bend + maxStraightEdgeBend(highestLatitude)

	// Tangents to a circle of radius 1/κ, at points an angle θ apart, meet (sec(θ/2) - 1)/κ
	// outside it, a little farther than the chord reaches inside. Solved here for θ/κ.
	deviation := maxDeviationMeters * mostBend
	segmentMeters := 2 * math.Atan(math.Sqrt(deviation*(2+deviation))) / mostBend
	return int(math.Ceil(meters / segmentMeters))
}

// maxStraightEdgeBend is the most that an edge straight in longitude and latitude bends on the
// earth, in radians per meter. By Clairaut's relation a geodesic's azimuth α turns by
// sin α · tan φ / R, and such an edge's by -sin α · cos² α · tan φ / R. They differ by
// sin α · (1 + cos² α) · tan φ / R, where sin α · (1 + cos² α) is at most 4/3 · √(2/3).
func maxStraightEdgeBend(latitude float64) float64 {
	const most = 1.0887
	return most * math.Tan(latitude*math.Pi/180) / minEarthRadiusMeters
}

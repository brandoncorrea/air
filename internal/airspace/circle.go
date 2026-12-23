package airspace

import (
	"fmt"
	"math"

	"github.com/peterstace/simplefeatures/geom"
)

const metersPerNauticalMile = 1852

// A circle within these limits and maxCurveLatitude bends the same way all round on GeoJSON's
// plane. The FAA's TFRs ran from 0.3 to 30 NM on 2026-12-23.
const (
	minRadius NauticalMiles = 0.01
	maxRadius NauticalMiles = 250
)

// NauticalMiles is a distance over the ground.
type NauticalMiles float64

// Circle is every position within a radius of its center, along the WGS 84 ellipsoid.
type Circle struct {
	circumference arc
	limits        BoundarySizeLimits
}

func NewCircle(center Position, radius NauticalMiles, limits BoundarySizeLimits) (Circle, error) {
	if err := radius.checkRange(); err != nil {
		return Circle{}, err
	}

	circumference := arc{center: center.point(), radiusMeters: radius.meters(), sweep: 2 * math.Pi}
	if err := checkLatitude(circumference.highestLatitude()); err != nil {
		return Circle{}, err
	}
	if err := limits.checkSegments(circumference.segments()); err != nil {
		return Circle{}, err
	}
	return Circle{circumference: circumference, limits: limits}, nil
}

// Grown holds all of the circle, for an area that limits flight. It reaches at most 0.5 m past it.
func (c Circle) Grown() (LateralBoundary, error) {
	return c.boundary(curve.tangents)
}

// Inscribed lies within the circle, for a part subtracted from an area that limits flight. It
// falls at most 0.5 m short of it.
func (c Circle) Inscribed() (LateralBoundary, error) {
	return c.boundary(curve.chords)
}

func (c Circle) boundary(alongside func(curve) []geom.XY) (LateralBoundary, error) {
	path := alongside(c.circumference.curve())
	path[len(path)-1] = path[0] // exactly, which rounding can keep a whole turn from doing
	return boundaryOf(polygonWithin(path).AsGeometry(), c.limits)
}

func (r NauticalMiles) meters() float64 { return float64(r) * metersPerNauticalMile }

func (r NauticalMiles) checkRange() error {
	if minRadius <= r && r <= maxRadius { // false for NaN
		return nil
	}
	return fmt.Errorf("radius of %v NM is outside %v to %v NM", r, minRadius, maxRadius)
}

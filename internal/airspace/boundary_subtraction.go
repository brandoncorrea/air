package airspace

import (
	"errors"
	"fmt"
	"math"

	"github.com/peterstace/simplefeatures/geom"
)

// splitErrorDegrees is more than rounding leaves, averaged along the area's edge. A split off by
// that much has gone wrong, which the overlay doesn't always report.
const splitErrorDegrees = 1e-11

// Without takes a part out of the area that the boundary encloses. Give it an Inscribed part when
// the area limits flight. Rounding can move an edge either way, usually by a few nanometers.
func (b LateralBoundary) Without(
	part LateralBoundary, limits BoundarySizeLimits,
) (LateralBoundary, error) {
	if !b.BoundingBox().Intersects(part.BoundingBox()) { // splitting compares every edge and corner
		return b, nil
	}

	shared, rest, err := b.splitBy(part)
	if err != nil {
		return LateralBoundary{}, fmt.Errorf("take a part out of a lateral boundary: %w", err)
	}
	if len(shared) == 0 {
		return b, nil
	}
	if len(rest) == 0 {
		return LateralBoundary{}, errors.New("part covers the whole lateral boundary")
	}
	return NewLateralBoundary(fromMultiPolygon(geom.NewMultiPolygon(rest)), limits)
}

func (b LateralBoundary) splitBy(part LateralBoundary) (shared, rest []geom.Polygon, err error) {
	part = part.sharingCornersWith(b)
	area, areaErr := b.alignedWith(part)
	excluded, partErr := part.alignedWith(b)
	if err := errors.Join(areaErr, partErr); err != nil {
		return nil, nil, err
	}

	within, err := geom.Intersection(area, excluded)
	if err != nil {
		return nil, nil, err
	}
	outside, err := geom.Difference(area, excluded)
	if err != nil {
		return nil, nil, err
	}
	return polygonsIn(within), polygonsIn(outside), checkSplit(area, within, outside)
}

func checkSplit(area, within, outside geom.Geometry) error {
	unaccounted := math.Abs(area.Area() - within.Area() - outside.Area())
	if math.Round(unaccounted/area.Boundary().Length()/splitErrorDegrees) != 0 {
		return fmt.Errorf("its two sides are %v square degrees off the whole", unaccounted)
	}
	return nil
}

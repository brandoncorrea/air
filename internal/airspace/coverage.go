package airspace

import (
	"fmt"

	"github.com/peterstace/simplefeatures/geom"
)

// Coverage is the region a source describes completely, made of one polygon or more. The
// zero value covers nothing.
type Coverage struct {
	region geom.Geometry
}

func NewCoverage(polygons []Polygon) (Coverage, error) {
	region, err := NewLateralBoundary(polygons, BoundarySizeLimits{})
	if err != nil {
		return Coverage{}, fmt.Errorf("coverage: %w", err)
	}
	return Coverage{region: region.polygons.AsGeometry()}, nil
}

// Contains reports whether all of box lies in the region, whose edges are part of it.
func (c Coverage) Contains(box BoundingBox) (bool, error) {
	for _, part := range box.cutAtAntimeridian() {
		contained, err := geom.Covers(c.region, part.asGeometry())
		if err != nil || !contained {
			return false, err
		}
	}
	return true, nil
}

func (c Coverage) IsUnset() bool { return c.region.IsEmpty() }

// asGeometry is a polygon, a line or a point. b must not cross the antimeridian.
func (b BoundingBox) asGeometry() geom.Geometry {
	return geom.NewEnvelopeXY(
		float64(b.southwest.longitude), float64(b.southwest.latitude),
		float64(b.northeast.longitude), float64(b.northeast.latitude),
	).AsGeometry()
}

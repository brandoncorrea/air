package airspace

import (
	"fmt"

	"github.com/peterstace/simplefeatures/geom"
)

// boundaryOf makes a lateral boundary of a shape whose longitudes may run past ±180°.
func boundaryOf(shape geom.Geometry, limits BoundarySizeLimits) (LateralBoundary, error) {
	pieces, err := cutAtAntimeridian(shape)
	if err != nil {
		return LateralBoundary{}, err
	}
	return NewLateralBoundary(fromMultiPolygon(pieces), limits)
}

// cutAtAntimeridian cuts a shape where it crosses the antimeridian (RFC 7946 §3.1.9), and turns
// its longitudes back to within ±180°. The shape has a corner within that range.
func cutAtAntimeridian(shape geom.Geometry) (geom.MultiPolygon, error) {
	if width := shape.Envelope().Width(); width > 360 { // some would lie outside every turn below
		return geom.MultiPolygon{}, fmt.Errorf(
			"boundary spans %v° of longitude, over the whole way round", width)
	}

	var pieces []geom.Polygon
	for _, turn := range []float64{-360, 0, 360} {
		piece, err := geom.Intersection(shape, worldTurnedBy(turn))
		if err != nil {
			return geom.MultiPolygon{}, fmt.Errorf("cut at the antimeridian: %w", err)
		}
		pieces = append(pieces, polygonsIn(turnBack(piece, turn))...)
	}
	return geom.NewMultiPolygon(pieces), nil
}

func worldTurnedBy(degrees float64) geom.Geometry {
	return geom.NewEnvelope(
		geom.XY{X: degrees - 180, Y: -90}, geom.XY{X: degrees + 180, Y: 90}).AsGeometry()
}

func turnBack(shape geom.Geometry, degrees float64) geom.Geometry {
	return shape.TransformXY(func(xy geom.XY) geom.XY {
		return geom.XY{X: xy.X - degrees, Y: xy.Y}
	})
}

// polygonsIn leaves out the points and lines where a shape only touches the antimeridian.
func polygonsIn(shape geom.Geometry) []geom.Polygon {
	var polygons []geom.Polygon
	for _, part := range shape.Dump() {
		if polygon, ok := part.AsPolygon(); ok && !polygon.IsEmpty() {
			polygons = append(polygons, polygon)
		}
	}
	return polygons
}

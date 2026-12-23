package airspace

import (
	"slices"

	"github.com/peterstace/simplefeatures/geom"
)

// BoundingBox is the smallest box that holds every polygon and doesn't cross the antimeridian,
// so a boundary cut there has one round the earth.
func (b LateralBoundary) BoundingBox() BoundingBox {
	southwest, northeast, _ := b.polygons.Envelope().MinMaxXYs()
	return BoundingBox{southwest: fromXY(southwest), northeast: fromXY(northeast)}
}

func fromXY(xy geom.XY) Position {
	return Position{longitude: Longitude(xy.X), latitude: Latitude(xy.Y)}
}

// Intersects reports whether box shares any point with the boundary or its inside, an edge or
// a corner included.
func (b LateralBoundary) Intersects(box BoundingBox) bool {
	return slices.ContainsFunc(box.planarParts(), func(part BoundingBox) bool {
		return geom.Intersects(b.polygons.AsGeometry(), part.asGeometry())
	})
}

// planarParts are the box's parts on either side of the antimeridian. That meridian is one
// line, but planar geometry holds -180° and 180° apart, so a box that touches it has it at both.
func (b BoundingBox) planarParts() []BoundingBox {
	parts := b.cutAtAntimeridian()
	if b.spans(180) {
		parts = append(parts, b.alongMeridian(-180), b.alongMeridian(180))
	}
	return parts
}

func (b BoundingBox) alongMeridian(longitude Longitude) BoundingBox {
	b.southwest.longitude, b.northeast.longitude = longitude, longitude
	return b
}

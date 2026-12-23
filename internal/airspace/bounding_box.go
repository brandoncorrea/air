package airspace

import (
	"fmt"
	"math"
)

// BoundingBox runs east from its southwest corner to its northeast one, so one whose west
// is greater than its east crosses the antimeridian (RFC 7946 §5.2).
type BoundingBox struct {
	southwest, northeast Position
}

func NewBoundingBox(southwest, northeast Position) (BoundingBox, error) {
	if southwest.latitude > northeast.latitude {
		return BoundingBox{}, fmt.Errorf(
			"south %v is greater than north %v", southwest.latitude, northeast.latitude)
	}
	return BoundingBox{southwest: southwest, northeast: northeast}, nil
}

// Intersects reports whether the boxes share any point, an edge or a corner included.
func (b BoundingBox) Intersects(other BoundingBox) bool {
	return b.meetsInLatitude(other) && b.meetsInLongitude(other)
}

func (b BoundingBox) meetsInLatitude(other BoundingBox) bool {
	return b.southwest.latitude <= other.northeast.latitude &&
		other.southwest.latitude <= b.northeast.latitude
}

// If two boxes share a longitude, the west edge of at least one lies within the other.
func (b BoundingBox) meetsInLongitude(other BoundingBox) bool {
	return b.spans(other.southwest.longitude) || other.spans(b.southwest.longitude)
}

func (b BoundingBox) spans(longitude Longitude) bool {
	west, east := b.southwest.longitude, b.northeast.longitude

	if math.Abs(float64(longitude)) == 180 { // -180° and 180° are one meridian
		return b.crossesAntimeridian() || west == -180 || east == 180
	}
	if b.crossesAntimeridian() {
		return west <= longitude || longitude <= east
	}
	return west <= longitude && longitude <= east
}

func (b BoundingBox) crossesAntimeridian() bool {
	return b.southwest.longitude > b.northeast.longitude
}

// cutAtAntimeridian returns the box in parts that don't cross the antimeridian.
func (b BoundingBox) cutAtAntimeridian() []BoundingBox {
	if !b.crossesAntimeridian() {
		return []BoundingBox{b}
	}
	western, eastern := b, b
	western.northeast.longitude = 180
	eastern.southwest.longitude = -180
	return []BoundingBox{western, eastern}
}

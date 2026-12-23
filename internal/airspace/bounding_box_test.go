package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestRejectsABoundingBoxWhoseSouthIsGreaterThanItsNorth(t *testing.T) {
	_, err := airspace.NewBoundingBox(position(t, -78, 39.5), position(t, -77, 38))

	require.EqualError(t, err, "south 39.5 is greater than north 38")
}

func TestIntersectsABoxThatSharesAnyPointWithIt(t *testing.T) {
	for name, tc := range map[string]struct{ first, second edges }{
		"boxes that overlap intersect": {
			edges{-80, 38, -77, 41}, edges{-78, 40, -75, 43},
		},
		"boxes that touch along a meridian intersect": {
			edges{-80, 38, -78, 40}, edges{-78, 38, -76, 40},
		},
		"boxes that touch along a parallel intersect": {
			edges{-80, 38, -78, 40}, edges{-80, 40, -78, 42},
		},
		"a point on a box's west edge intersects it": {
			edges{-80, 38, -78, 40}, edges{-80, 39, -80, 39},
		},
		"a box across the antimeridian intersects one west of it": {
			edges{170, 50, -170, 55}, edges{175, 50, 178, 55},
		},
		"a box across the antimeridian intersects one east of it": {
			edges{170, 50, -170, 55}, edges{-178, 50, -175, 55},
		},
		"a box across the antimeridian intersects one that touches its east edge": {
			edges{170, 50, -170, 55}, edges{-170, 50, -160, 55},
		},
		"two boxes across the antimeridian from one west edge intersect": {
			edges{170, 50, -170, 55}, edges{170, 50, -175, 55},
		},
		"boxes that touch from either side of the antimeridian intersect": {
			edges{170, 50, 180, 55}, edges{-180, 50, -170, 55},
		},
		"a box across the antimeridian intersects one that starts on it": {
			edges{170, 50, -170, 55}, edges{-180, 50, -175, 55},
		},
		"boxes that both start on the antimeridian intersect": {
			edges{-180, 50, -170, 55}, edges{-180, 50, -175, 55},
		},
	} {
		t.Run(name, func(t *testing.T) {
			first, second := boundingBox(t, tc.first), boundingBox(t, tc.second)

			require.True(t, first.Intersects(second))
			require.True(t, second.Intersects(first))
		})
	}
}

func TestDoesNotIntersectABoxApartFromIt(t *testing.T) {
	for name, tc := range map[string]struct{ first, second edges }{
		"boxes apart in longitude don't intersect": {
			edges{-80, 38, -78, 40}, edges{-77, 38, -75, 40},
		},
		"boxes apart in latitude don't intersect": {
			edges{-80, 38, -78, 40}, edges{-80, 41, -78, 43},
		},
		"a box across the antimeridian doesn't intersect one on the far side of the earth": {
			edges{170, 50, -170, 55}, edges{-10, 50, 10, 55},
		},
		"a box that starts on the antimeridian doesn't intersect one apart from it": {
			edges{-180, 50, -170, 55}, edges{-80, 50, -70, 55},
		},
		"a box without width doesn't reach across the antimeridian": {
			edges{-80, 38, -80, 40}, edges{-77, 38, -75, 40},
		},
	} {
		t.Run(name, func(t *testing.T) {
			first, second := boundingBox(t, tc.first), boundingBox(t, tc.second)

			require.False(t, first.Intersects(second))
			require.False(t, second.Intersects(first))
		})
	}
}

// edges are a bounding box's west, south, east and north, in GeoJSON's order.
type edges [4]float64

func boundingBox(t *testing.T, e edges) airspace.BoundingBox {
	t.Helper()
	box, err := airspace.NewBoundingBox(
		position(t, airspace.Longitude(e[0]), airspace.Latitude(e[1])),
		position(t, airspace.Longitude(e[2]), airspace.Latitude(e[3])),
	)
	require.NoError(t, err)
	return box
}

func position(t *testing.T, longitude airspace.Longitude, latitude airspace.Latitude) airspace.Position {
	t.Helper()
	p, err := airspace.NewPosition(longitude, latitude)
	require.NoError(t, err)
	return p
}

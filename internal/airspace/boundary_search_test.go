package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestABoundingBoxHoldsEveryPolygonOfALateralBoundary(t *testing.T) {
	boundary := newBoundary(t, restrictedAreaWithAHole(t), islandToItsEast(t))

	require.Equal(t, boundingBox(t, edges{-78, 38, -74, 40}), boundary.BoundingBox())
}

func TestALateralBoundaryIntersectsABoxThatSharesAnyPointWithIt(t *testing.T) {
	boundary := newBoundary(t, restrictedAreaWithAHole(t), islandToItsEast(t))

	for name, box := range map[string]edges{
		"a box inside a polygon, with no vertex in it, intersects": {-77.9, 38.9, -77.8, 39.1},
		"a box around every polygon intersects":                    {-80, 30, -70, 50},
		"a box that touches an edge intersects":                    {-79, 38.9, -78, 39.1},
		"a box in a hole that touches its edge intersects":         {-77.5, 38.9, -77, 39.1},
		"a box over the last polygon alone intersects":             {-74.2, 38.1, -73, 38.2},
	} {
		t.Run(name, func(t *testing.T) {
			require.True(t, boundary.Intersects(boundingBox(t, box)))
		})
	}
}

func TestALateralBoundaryDoesNotIntersectABoxApartFromIt(t *testing.T) {
	boundary := newBoundary(t, restrictedAreaWithAHole(t), islandToItsEast(t))

	for name, box := range map[string]edges{
		"a box inside a hole doesn't intersect":                                          {-77.2, 38.9, -77, 39.1},
		"a box between two polygons doesn't intersect":                                   {-75.8, 38.1, -75.2, 38.2},
		"a box across the antimeridian, on the far side of the earth, doesn't intersect": {170, 30, -170, 50},
	} {
		t.Run(name, func(t *testing.T) {
			require.False(t, boundary.Intersects(boundingBox(t, box)))
		})
	}
}

func TestALateralBoundaryIntersectsABoxThatMeetsItAtOrAcrossTheAntimeridian(t *testing.T) {
	westOfIt := newBoundary(t, airspace.Polygon{ring(t, 175, 50, 180, 50, 180, 55, 175, 50)})
	eastOfIt := newBoundary(t, airspace.Polygon{ring(t, -180, 50, -175, 50, -180, 55, -180, 50)})

	for name, tc := range map[string]struct {
		boundary airspace.LateralBoundary
		box      edges
	}{
		"a box across it reaches a boundary on its west": {westOfIt, edges{178, 51, -170, 52}},
		"a box across it reaches a boundary on its east": {eastOfIt, edges{170, 51, -178, 52}},
		"a box that ends on it touches a boundary that starts on it": {
			eastOfIt, edges{170, 51, 180, 52},
		},
		"a box that starts on it touches a boundary that ends on it": {
			westOfIt, edges{-180, 51, -170, 52},
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.True(t, tc.boundary.Intersects(boundingBox(t, tc.box)))
		})
	}
}

func TestALateralBoundaryOnTheAntimeridianDoesNotIntersectABoxApartFromIt(t *testing.T) {
	boundary := newBoundary(t, airspace.Polygon{ring(t, -180, 50, -175, 50, -180, 55, -180, 50)})

	for name, box := range map[string]edges{
		"a box north of it that ends on the antimeridian doesn't intersect": {170, 56, 180, 57},
		"a box that stops short of the antimeridian doesn't intersect":      {170, 51, 179, 52},
	} {
		t.Run(name, func(t *testing.T) {
			require.False(t, boundary.Intersects(boundingBox(t, box)))
		})
	}
}

func newBoundary(t *testing.T, polygons ...airspace.Polygon) airspace.LateralBoundary {
	t.Helper()
	boundary, err := airspace.NewLateralBoundary(polygons, defaultLimits())
	require.NoError(t, err)
	return boundary
}

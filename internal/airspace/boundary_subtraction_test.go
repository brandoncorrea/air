package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestSubtractsAPartFromALateralBoundary(t *testing.T) {
	for name, tc := range map[string]struct {
		part     airspace.LinearRing
		expected []airspace.Polygon
	}{
		"a part inside the area leaves a hole": {
			ring(t, -77.5, 38.5, -76.5, 38.5, -76.5, 39.5, -77.5, 39.5, -77.5, 38.5),
			[]airspace.Polygon{{
				ring(t, -78, 40, -78, 38, -76, 38, -76, 40, -78, 40),
				ring(t, -76.5, 38.5, -77.5, 38.5, -77.5, 39.5, -76.5, 39.5, -76.5, 38.5),
			}},
		},
		"a part across the area's edge cuts it": {
			ring(t, -76.5, 38.5, -75, 38.5, -75, 39.5, -76.5, 39.5, -76.5, 38.5),
			[]airspace.Polygon{{ring(t,
				-76, 38, -76, 38.5, -76.5, 38.5, -76.5, 39.5, -76, 39.5, -76, 40, -78, 40, -78, 38,
				-76, 38)}},
		},
		"a part through the area's middle leaves two polygons": {
			ring(t, -79, 38.5, -75, 38.5, -75, 39.5, -79, 39.5, -79, 38.5),
			[]airspace.Polygon{
				{ring(t, -76, 38, -76, 38.5, -78, 38.5, -78, 38, -76, 38)},
				{ring(t, -78, 40, -78, 39.5, -76, 39.5, -76, 40, -78, 40)},
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			rest, err := squareArea(t).Without(newBoundary(t, airspace.Polygon{tc.part}), defaultLimits())

			require.NoError(t, err)
			require.Equal(t, tc.expected, rest.Polygons())
		})
	}
}

func TestLeavesALateralBoundaryUnchangedByAPartThatTakesNothingOut(t *testing.T) {
	for name, part := range map[string]airspace.LinearRing{
		"a part that lies outside the area changes nothing": ring(t,
			-75, 38, -74, 38, -74, 39, -75, 38),
		"a part that shares some of the area's edge changes nothing": ring(t,
			-76, 38.5, -75, 38.5, -75, 39.5, -76, 39.5, -76, 38.5),
		"a part that touches the area's edge at a point changes nothing": ring(t,
			-76, 39, -75, 38.5, -75, 39.5, -76, 39),
	} {
		t.Run(name, func(t *testing.T) {
			area := squareArea(t)

			rest, err := area.Without(newBoundary(t, airspace.Polygon{part}), defaultLimits())

			require.NoError(t, err)
			require.Equal(t, area, rest)
		})
	}
}

// Each pair shares an edge that is one line but for the rounding of its corners to float64s.
func TestLeavesALateralBoundaryUnchangedByAPartThatOnlyRoundingPutsInside(t *testing.T) {
	below := newBoundary(t, airspace.Polygon{ring(t, -76.2, 38.1, -75, 38.1, -75, 38.7, -76.2, 38.1)})
	above := newBoundary(t, airspace.Polygon{
		ring(t, -75.8, 38.3, -75.4, 38.5, -76.2, 39, -75.8, 38.3),
	})
	toItsWest := newBoundary(t, airspace.Polygon{
		ring(t, -77.99999999999999, 38.5, -77.99999999999999, 39.5, -79, 39, -77.99999999999999, 38.5),
	})
	toItsEast := newBoundary(t, airspace.Polygon{
		ring(t, -76.00000000000001, 38.5, -75, 39, -76.00000000000001, 39.5, -76.00000000000001, 38.5),
	})

	for name, tc := range map[string]struct{ area, part airspace.LateralBoundary }{
		"a part whose corners lie on the area's edge changes nothing": {below, above},
		"a part whose edge the area's corners lie on changes nothing": {above, below},
		"a part a hair over the area's west edge changes nothing":     {squareArea(t), toItsWest},
		"a part a hair over the area's east edge changes nothing":     {squareArea(t), toItsEast},
	} {
		t.Run(name, func(t *testing.T) {
			rest, err := tc.area.Without(tc.part, defaultLimits())

			require.NoError(t, err)
			require.Equal(t, tc.area, rest)
		})
	}
}

// The part's top corners lie on the area's slanted edge as published, but a hair to either side
// once each coordinate is rounded to a float64.
func TestLeavesNothingAlongAnEdgeThatAPartTakesOut(t *testing.T) {
	area := newBoundary(t, airspace.Polygon{
		ring(t, -77.5, 38.4, -76.3, 38.4, -76.3, 39.2, -77.5, 38.4),
	})
	part := newBoundary(t, airspace.Polygon{
		ring(t, -76.6, 38.4, -76.6, 39, -76.9, 38.8, -77.2, 38.6, -76.6, 38.4),
	})

	rest, err := area.Without(part, defaultLimits())

	require.NoError(t, err)
	requireSamePolygons(t, []airspace.Polygon{
		{ring(t, -77.5, 38.4, -76.6, 38.4, -77.2, 38.6, -77.5, 38.4)},
		{ring(t, -76.3, 39.2, -76.6, 39, -76.6, 38.4, -76.3, 38.4, -76.3, 39.2)},
	}, rest.Polygons())
}

// The first part cuts the area's slanted edge at a corner that comes out as -77.8 38.199999999999996.
func TestSubtractsAPartWithACornerWhereAnEarlierPartCutTheEdge(t *testing.T) {
	area := newBoundary(t, airspace.Polygon{
		ring(t, -78, 38, -77.4, 38, -77.4, 38.4, -77.6, 38.4, -78, 38),
	})
	first := newBoundary(t, airspace.Polygon{ring(t, -77.9, 38.3, -77.7, 38.1, -77.5, 38.3, -77.9, 38.3)})
	second := newBoundary(t, airspace.Polygon{ring(t, -77.8, 38.2, -77.9, 38.1, -77.7, 38, -77.8, 38.2)})
	cut, err := area.Without(first, defaultLimits())
	require.NoError(t, err)

	rest, err := cut.Without(second, defaultLimits())

	require.NoError(t, err)
	requireSamePolygons(t, []airspace.Polygon{
		{ring(t,
			-77.7, 38.1, -77.8, 38.2, -77.7, 38, -77.4, 38, -77.4, 38.4, -77.6, 38.4, -77.7, 38.3,
			-77.5, 38.3, -77.7, 38.1)},
		{ring(t, -78, 38, -77.7, 38, -77.9, 38.1, -78, 38)},
	}, rest.Polygons())
}

// The part's last edge runs back along the one before it, and both along the area's slanted edge,
// but for the hair that rounding leaves between them.
func TestRejectsSubtractingAPartThatFoldsBackAlongTheAreasEdge(t *testing.T) {
	area := newBoundary(t, airspace.Polygon{
		ring(t, -77, 39.4, -76.4, 40.4, -75.8, 41.4, -77.3, 41.4, -77, 39.4),
	})
	part := newBoundary(t, airspace.Polygon{
		ring(t, -76.7, 39.9, -76.9, 40.7, -77, 39.4, -76.1, 40.9, -76.7, 39.9),
	})

	_, err := area.Without(part, defaultLimits())

	require.ErrorContains(t, err,
		"take a part out of a lateral boundary: lateral boundary has no well-defined inside: ")
}

// The area is a sliver along the part's edge, about as wide as the overlay's own tolerance, and the
// overlay reports no error for it.
func TestRejectsASubtractionThatTheOverlayGetsWrong(t *testing.T) {
	area := newBoundary(t, airspace.Polygon{ring(t,
		-98.50589179384069, 50.14893113379532, -98.49737758345275, 50.19826736058187,
		-98.5122827987, 50.11189798098809, -98.50589179384069, 50.14893113379532)})
	part := newBoundary(t, airspace.Polygon{ring(t,
		-98.50161773607725, 50.17369738837963, -98.44849128482258, 50.48154372006706,
		-99, 50, -98.50161773607725, 50.17369738837963)})

	_, err := area.Without(part, defaultLimits())

	require.ErrorContains(t, err, "take a part out of a lateral boundary: its two sides are ")
}

func TestRejectsSubtractingAPartThatCoversTheWholeArea(t *testing.T) {
	part := newBoundary(t, airspace.Polygon{ring(t, -79, 37, -75, 37, -75, 41, -79, 41, -79, 37)})

	_, err := squareArea(t).Without(part, defaultLimits())

	require.EqualError(t, err, "part covers the whole lateral boundary")
}

func TestRejectsWhatIsLeftOverASizeLimit(t *testing.T) {
	throughTheMiddle := newBoundary(t, airspace.Polygon{
		ring(t, -79, 38.5, -75, 38.5, -75, 39.5, -79, 39.5, -79, 38.5),
	})

	_, err := squareArea(t).Without(throughTheMiddle, airspace.BoundarySizeLimits{Polygons: 1})

	require.EqualError(t, err, "lateral boundary has 2 polygons, over the size limit of 1")
}

func squareArea(t *testing.T) airspace.LateralBoundary {
	t.Helper()
	return newBoundary(t, airspace.Polygon{ring(t, -78, 38, -76, 38, -76, 40, -78, 40, -78, 38)})
}

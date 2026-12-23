package airspace_test

import (
	"slices"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestHoldsEveryPolygonOfALateralBoundary(t *testing.T) {
	polygons := []airspace.Polygon{restrictedAreaWithAHole(t), islandToItsEast(t)}

	boundary, err := airspace.NewLateralBoundary(polygons, defaultLimits())

	require.NoError(t, err)
	require.Equal(t, polygons, boundary.Polygons())
}

func TestWindsExteriorsCounterclockwiseAndHolesClockwise(t *testing.T) {
	rightHanded := restrictedAreaWithAHole(t)

	boundary, err := airspace.NewLateralBoundary([]airspace.Polygon{
		{reversed(rightHanded[0]), reversed(rightHanded[1])},
		{reversed(islandToItsEast(t)[0])},
	}, defaultLimits())

	require.NoError(t, err)
	require.Equal(t, []airspace.Polygon{rightHanded, islandToItsEast(t)}, boundary.Polygons())
}

func TestALateralBoundaryIsTheSameReadBackFromWKB(t *testing.T) {
	// No decimal of six places, nor a float32, holds these.
	third := airspace.Polygon{ring(t, -100.0/3, 10.0/3, -30, 10.0/3, -30, 5, -100.0/3, 10.0/3)}
	boundary := newBoundary(t, restrictedAreaWithAHole(t), third)

	readBack, err := airspace.LateralBoundaryFromWKB(boundary.WKB())

	require.NoError(t, err)
	require.Equal(t, boundary, readBack)
}

func TestRejectsWKBThatHoldsNoLateralBoundary(t *testing.T) {
	_, err := airspace.LateralBoundaryFromWKB(newBoundary(t, islandToItsEast(t)).WKB()[:20])
	require.ErrorContains(t, err, "read a lateral boundary from WKB: ")

	_, err = airspace.LateralBoundaryFromWKB(geom.NewPoint(geom.Coordinates{}).AsBinary())
	require.EqualError(t, err, "read a lateral boundary from WKB: it holds a Point")
}

func TestKeepsALateralBoundaryWhenItsPolygonsAreLaterChanged(t *testing.T) {
	polygons := []airspace.Polygon{islandToItsEast(t)}
	boundary, err := airspace.NewLateralBoundary(polygons, defaultLimits())
	require.NoError(t, err)

	polygons[0][0][1] = position(t, 0, 0)

	require.Equal(t, []airspace.Polygon{islandToItsEast(t)}, boundary.Polygons())
}

func TestRejectsALateralBoundaryThatEnclosesNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		polygons []airspace.Polygon
		message  string
	}{
		"a boundary without polygons is rejected": {
			nil, "lateral boundary has no polygons",
		},
		"a polygon without rings is rejected": {
			[]airspace.Polygon{islandToItsEast(t), {}}, "polygon at index 1: has no rings",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewLateralBoundary(tc.polygons, defaultLimits())

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestRejectsAMalformedRing(t *testing.T) {
	for name, tc := range map[string]struct {
		ring    airspace.LinearRing
		message string
	}{
		"a ring of three positions is rejected": {
			ring(t, -78, 38, -76, 38, -78, 38), "has 3 positions, fewer than 4",
		},
		"a ring whose last position differs from its first is rejected": {
			ring(t, -78, 38, -76, 38, -76, 40, -78, 40),
			"isn't closed: it starts at [-78, 38] and ends at [-78, 40]",
		},
		"a ring with an edge eastward over more than 180° of longitude is rejected": {
			ring(t, -90.5, 38, 90, 38, 0, 60, -90.5, 38),
			"its edge from [-90.5, 38] to [90, 38] spans more than 180° of longitude",
		},
		"a ring with an edge westward over more than 180° of longitude is rejected": {
			ring(t, 170, 50, 170, 55, -170, 55, 170, 50),
			"its edge from [170, 55] to [-170, 55] spans more than 180° of longitude",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewLateralBoundary([]airspace.Polygon{{tc.ring}}, defaultLimits())

			require.EqualError(t, err, "polygon at index 0: ring at index 0: "+tc.message)
		})
	}
}

func TestAcceptsAnEdgeAcross180DegreesOfLongitude(t *testing.T) {
	_, err := airspace.NewLateralBoundary([]airspace.Polygon{
		{ring(t, -90, 38, 90, 38, 0, 60, -90, 38)},
	}, defaultLimits())

	require.NoError(t, err)
}

func TestReportsEveryProblemInALateralBoundary(t *testing.T) {
	tooShort := ring(t, -78, 38, -76, 38, -78, 38)
	unclosedAndTooWide := ring(t, 170, 50, -170, 50, -170, 55, 170, 55)

	_, err := airspace.NewLateralBoundary([]airspace.Polygon{
		{tooShort, unclosedAndTooWide}, {tooShort},
	}, defaultLimits())

	require.EqualError(t, err, `polygon at index 0: ring at index 0: has 3 positions, fewer than 4
polygon at index 0: ring at index 1: isn't closed: it starts at [170, 50] and ends at [170, 55]
polygon at index 0: ring at index 1: its edge from [170, 50] to [-170, 50] spans more than 180° of longitude
polygon at index 1: ring at index 0: has 3 positions, fewer than 4`)
}

func TestRejectsPolygonsWithoutAWellDefinedInside(t *testing.T) {
	exterior := restrictedAreaWithAHole(t)[0]

	for name, polygons := range map[string][]airspace.Polygon{
		"a ring that crosses itself is rejected": {
			{ring(t, -78, 38, -76, 40, -76, 38, -78, 41, -78, 38)},
		},
		"a ring that touches itself at a point is rejected": {
			{ring(t, -78, 38, -77, 39, -76, 38, -76, 40, -77, 39, -78, 40, -78, 38)},
		},
		"a ring that runs out and back without area is rejected": {
			{ring(t, -78, 38, -77, 39, -76, 40, -78, 38)},
		},
		"a hole outside its exterior is rejected": {
			{exterior, islandToItsEast(t)[0]},
		},
		"polygons that overlap are rejected": {
			{exterior}, {ring(t, -77, 38.5, -75, 38.5, -75, 39.5, -77, 39.5, -77, 38.5)},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewLateralBoundary(polygons, defaultLimits())

			require.ErrorContains(t, err, "lateral boundary has no well-defined inside: ")
		})
	}
}

// These rings are flat as published, but not once each coordinate is rounded to a float64.
func TestRejectsAFlatRingInDecimalDegrees(t *testing.T) {
	exterior := ring(t, -74.8, 38.7, -73.9, 39.4, -73, 40.1, -74.8, 38.7)
	hole := ring(t, -77.9, 38.1, -77.2, 38.7, -76.5, 39.3, -77.9, 38.1)

	_, err := airspace.NewLateralBoundary([]airspace.Polygon{
		{exterior}, {restrictedAreaWithAHole(t)[0], hole},
	}, defaultLimits())

	require.EqualError(t, err, `polygon at index 0: ring at index 0: has no area: it averages under 1e-12° wide
polygon at index 1: ring at index 1: has no area: it averages under 1e-12° wide`)
}

func TestTellsAFlatRingFromASliverByItsWidth(t *testing.T) {
	strip := func(width float64) []airspace.Polygon {
		return []airspace.Polygon{{ring(t, 0, 0, 1, 0, 1, width, 0, width, 0, 0)}}
	}

	_, err := airspace.NewLateralBoundary(strip(0.99e-12), defaultLimits())
	require.ErrorContains(t, err, "has no area")

	atTheMinimum := strip(1.000000000001e-12) // over its perimeter, which its ends lengthen
	_, err = airspace.NewLateralBoundary(atTheMinimum, defaultLimits())
	require.NoError(t, err)
}

func TestAcceptsALateralBoundaryAsLargeAsItsSizeLimits(t *testing.T) {
	_, err := airspace.NewLateralBoundary(
		[]airspace.Polygon{restrictedAreaWithAHole(t), islandToItsEast(t)},
		airspace.BoundarySizeLimits{PositionsPerRing: 5, RingsPerPolygon: 2, Polygons: 2})

	require.NoError(t, err)
}

func TestRejectsALateralBoundaryOverASizeLimit(t *testing.T) {
	polygons := []airspace.Polygon{restrictedAreaWithAHole(t), islandToItsEast(t)}

	for name, tc := range map[string]struct {
		limits  airspace.BoundarySizeLimits
		message string
	}{
		"a ring of too many positions is rejected": {
			airspace.BoundarySizeLimits{PositionsPerRing: 4},
			`polygon at index 0: ring at index 0: has 5 positions, over the size limit of 4
polygon at index 0: ring at index 1: has 5 positions, over the size limit of 4`,
		},
		"a polygon of too many rings is rejected": {
			airspace.BoundarySizeLimits{RingsPerPolygon: 1},
			"polygon at index 0: has 2 rings, over the size limit of 1",
		},
		"a boundary of too many polygons is rejected": {
			airspace.BoundarySizeLimits{Polygons: 1},
			"lateral boundary has 2 polygons, over the size limit of 1",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewLateralBoundary(polygons, tc.limits)

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestLimitsALateralBoundarysSizeByDefault(t *testing.T) {
	for name, tc := range map[string]struct {
		polygons []airspace.Polygon
		message  string
	}{
		"a ring holds at most 200,000 positions": {
			[]airspace.Polygon{{make(airspace.LinearRing, 200_001)}},
			"polygon at index 0: ring at index 0: has 200001 positions, over the size limit of 200000",
		},
		"a polygon holds at most 100 rings": {
			[]airspace.Polygon{make(airspace.Polygon, 101)},
			"polygon at index 0: has 101 rings, over the size limit of 100",
		},
		"a boundary holds at most 20 polygons": {
			make([]airspace.Polygon, 21),
			"lateral boundary has 21 polygons, over the size limit of 20",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewLateralBoundary(tc.polygons, defaultLimits())

			require.EqualError(t, err, tc.message)
		})
	}
}

func defaultLimits() airspace.BoundarySizeLimits { return airspace.BoundarySizeLimits{} }

// restrictedAreaWithAHole follows the right-hand rule, as islandToItsEast does.
func restrictedAreaWithAHole(t *testing.T) airspace.Polygon {
	t.Helper()
	return airspace.Polygon{
		ring(t, -78, 38, -76, 38, -76, 40, -78, 40, -78, 38),
		ring(t, -77.5, 38.5, -77.5, 39.5, -76.5, 39.5, -76.5, 38.5, -77.5, 38.5),
	}
}

func islandToItsEast(t *testing.T) airspace.Polygon {
	t.Helper()
	return airspace.Polygon{ring(t, -75, 38, -74, 38, -74, 39, -75, 38)}
}

func reversed(ring airspace.LinearRing) airspace.LinearRing {
	backwards := slices.Clone(ring)
	slices.Reverse(backwards)
	return backwards
}

// ring takes each position's longitude, then its latitude.
func ring(t *testing.T, coordinates ...float64) airspace.LinearRing {
	t.Helper()
	var r airspace.LinearRing
	for i := 0; i < len(coordinates); i += 2 {
		r = append(r, position(t,
			airspace.Longitude(coordinates[i]), airspace.Latitude(coordinates[i+1])))
	}
	return r
}

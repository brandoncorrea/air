package airspace_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/geodesic"
)

const (
	metersPerNauticalMile = 1852

	// touchingMeters allows for float64 noise where a boundary touches the true curve.
	touchingMeters = 1e-6
)

// circles range over where US airspace lies and how large it is, to the limits air accepts.
func circles(t *testing.T) map[string]trueCircle {
	t.Helper()
	return map[string]trueCircle{
		"0.3 NM in Florida":         {position(t, -80.6, 28.5), 0.3},
		"30 NM around Washington":   {position(t, -77.0365, 38.8977), 30},
		"3 NM in American Samoa":    {position(t, -170.7, -14.3), 3},
		"10 NM on the equator":      {position(t, -90, 0), 10},
		"250 NM in northern Alaska": {position(t, -150, 70), 250},
		"250 NM, up to 85° north":   {position(t, -150, 80.8), 250},
		"0.0105 NM, near 85° north": {position(t, -150, 84.9), 0.0105},
		"0.01 NM":                   {position(t, -100, 40), 0.01},
	}
}

func TestGrowsACircleToHoldAllOfTheTrueOne(t *testing.T) {
	for name, truth := range circles(t) {
		t.Run(name, func(t *testing.T) {
			circle, err := airspace.NewCircle(truth.center, truth.radius, defaultLimits())
			require.NoError(t, err)

			grown, err := circle.Grown()

			require.NoError(t, err)
			nearest, farthest := truth.metersOutside(t, grown)
			require.GreaterOrEqual(t, nearest, -touchingMeters)
			require.LessOrEqual(t, farthest, maxDeviation+touchingMeters)
		})
	}
}

func TestInscribesACircleWithinTheTrueOne(t *testing.T) {
	for name, truth := range circles(t) {
		t.Run(name, func(t *testing.T) {
			circle, err := airspace.NewCircle(truth.center, truth.radius, defaultLimits())
			require.NoError(t, err)

			inscribed, err := circle.Inscribed()

			require.NoError(t, err)
			nearest, farthest := truth.metersOutside(t, inscribed)
			require.LessOrEqual(t, farthest, touchingMeters)
			require.GreaterOrEqual(t, nearest, -maxDeviation-touchingMeters)
		})
	}
}

func TestRejectsACircleItCannotDensify(t *testing.T) {
	for name, tc := range map[string]struct {
		latitude airspace.Latitude
		radius   airspace.NauticalMiles
		message  string
	}{
		"a radius under 0.01 NM is rejected": {
			40, 0.0099, "radius of 0.0099 NM is outside 0.01 to 250 NM",
		},
		"a radius over 250 NM is rejected": {
			40, 250.1, "radius of 250.1 NM is outside 0.01 to 250 NM",
		},
		"a radius that isn't a number is rejected": {
			40, airspace.NauticalMiles(math.NaN()), "radius of NaN NM is outside 0.01 to 250 NM",
		},
		"a circle past 85° north is rejected": {
			84.6, 25, "could reach 85.02° of latitude, over the maximum of 85°",
		},
		"a circle past 85° south is rejected": {
			-84.6, 25, "could reach 85.02° of latitude, over the maximum of 85°",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewCircle(position(t, -100, tc.latitude), tc.radius, defaultLimits())

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAcceptsACircleThatCouldJustReach85Degrees(t *testing.T) {
	_, err := airspace.NewCircle(position(t, -100, 84.64), 21.5, defaultLimits())

	require.NoError(t, err)
}

// With 13, tangents would meet 0.58 m outside the circle.
func TestCutsASmallCircleIntoNoMoreEdgesThanItNeeds(t *testing.T) {
	circle, err := airspace.NewCircle(position(t, -100, 40), 0.0104, defaultLimits())
	require.NoError(t, err)

	inscribed, err := circle.Inscribed()

	require.NoError(t, err)
	require.Len(t, inscribed.Polygons()[0][0], 14+1)
}

func TestRejectsACircleOfMoreSegmentsThanARingMayHavePositions(t *testing.T) {
	washington := position(t, -77.0365, 38.8977)

	_, err := airspace.NewCircle(
		washington, 30, airspace.BoundarySizeLimits{PositionsPerRing: 744})
	require.NoError(t, err)

	_, err = airspace.NewCircle(
		washington, 30, airspace.BoundarySizeLimits{PositionsPerRing: 743})
	require.EqualError(t, err, "cuts into 744 segments, over the size limit of 743 positions")
}

func TestCutsACircleNoFinerThanItsDeviationNeeds(t *testing.T) {
	circle, err := airspace.NewCircle(position(t, -77.0365, 38.8977), 30, defaultLimits())
	require.NoError(t, err)

	grown, err := circle.Grown()

	require.NoError(t, err)
	require.InDelta(t, 750, len(grown.Polygons()[0][0]), 10)
}

type trueCircle struct {
	center airspace.Position
	radius airspace.NauticalMiles
}

// metersOutside is how far the boundary's edge lies outside the circle, at its nearest to the
// center and its farthest. It is negative inside.
func (c trueCircle) metersOutside(
	t *testing.T, boundary airspace.LateralBoundary,
) (nearest, farthest float64) {
	t.Helper()
	require.Len(t, boundary.Polygons(), 1)
	require.Len(t, boundary.Polygons()[0], 1)

	nearest, farthest = math.Inf(1), math.Inf(-1)
	for _, point := range pointsAlong(boundary.Polygons()[0][0]) {
		_, meters, err := geodesic.Between(pointAt(c.center), point)
		require.NoError(t, err)
		outside := meters - float64(c.radius)*metersPerNauticalMile
		nearest, farthest = min(nearest, outside), max(farthest, outside)
	}
	return nearest, farthest
}

// pointsAlong takes a ring's corners and the middle of each edge, on GeoJSON's straight edges.
func pointsAlong(ring airspace.LinearRing) []geodesic.Point {
	var points []geodesic.Point
	for i, to := range ring[1:] {
		start, end := pointAt(ring[i]), pointAt(to)
		for step := range 2 {
			share := float64(step) / 2
			points = append(points, geodesic.Point{
				Longitude: start.Longitude + share*(end.Longitude-start.Longitude),
				Latitude:  start.Latitude + share*(end.Latitude-start.Latitude),
			})
		}
	}
	return points
}

func pointAt(p airspace.Position) geodesic.Point {
	return geodesic.Point{Longitude: float64(p.Longitude()), Latitude: float64(p.Latitude())}
}

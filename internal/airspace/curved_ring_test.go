package airspace_test

import (
	"math"
	"slices"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/geodesic"
)

const (
	maxDeviation = 0.5 // meters

	// touchingTruth allows, in meters, for a true edge drawn as points up to 400 m apart.
	touchingTruth = 1e-2
)

func greatCircleRings(t *testing.T) map[string][]airspace.Position {
	t.Helper()
	return map[string][]airspace.Position{
		"a TFR on Guam": {
			position(t, 145.13527778, 13.64166667), position(t, 144.74694444, 13.47666667),
			position(t, 144.63722222, 13.51194444), position(t, 144.61944444, 13.5875),
		},
		"edges of 50 NM in Alaska": {
			position(t, -157, 64.5), position(t, -155, 64.4), position(t, -155.2, 63.6), position(t, -157, 63.7),
		},
		"edges almost along meridians, which barely bend": {
			position(t, -100, 40), position(t, -99, 40),
			position(t, -99.000000000001, 41), position(t, -100.0000000000003, 41),
		},
		"a notched area in American Samoa": {
			position(t, -171, -14), position(t, -170.5, -14.1), position(t, -170, -14),
			position(t, -170, -14.6), position(t, -170.5, -14.3), position(t, -171, -14.6),
		},
	}
}

func TestGrowsARingOfGreatCirclesToHoldAllOfTheTrueOne(t *testing.T) {
	for name, corners := range bothWindings(greatCircleRings(t)) {
		t.Run(name, func(t *testing.T) {
			truth := trueRing(t, corners)

			grown, err := greatCircleRing(t, corners).Grown()

			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, truth, ringOf(t, grown)), touchingTruth)
			require.LessOrEqual(t, metersOutside(t, ringOf(t, grown), truth), maxDeviation+touchingTruth)
		})
	}
}

func TestInscribesARingOfGreatCirclesWithinTheTrueOne(t *testing.T) {
	for name, corners := range bothWindings(greatCircleRings(t)) {
		t.Run(name, func(t *testing.T) {
			truth := trueRing(t, corners)

			inscribed, err := greatCircleRing(t, corners).Inscribed()

			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, ringOf(t, inscribed), truth), touchingTruth)
			require.LessOrEqual(t, metersOutside(t, truth, ringOf(t, inscribed)), maxDeviation+touchingTruth)
		})
	}
}

func TestKeepsARingsCornersExactly(t *testing.T) {
	for name, corners := range greatCircleRings(t) {
		t.Run(name, func(t *testing.T) {
			grown, err := greatCircleRing(t, corners).Grown()

			require.NoError(t, err)
			require.Subset(t, grown.Polygons()[0][0], corners)
		})
	}
}

func TestRejectsARingItCannotDensify(t *testing.T) {
	corner := position(t, -100, 40)

	for name, tc := range map[string]struct {
		corners []airspace.Position
		message string
	}{
		"a ring without edges is rejected": {
			nil, "ring has 0 edges, fewer than 2",
		},
		"a ring of one edge is rejected": {
			[]airspace.Position{corner}, "ring has 1 edges, fewer than 2",
		},
		"an edge to its own start is rejected": {
			[]airspace.Position{corner, position(t, -99, 40), position(t, -99, 40)},
			"edge at index 1: starts and ends at [-99, 40]",
		},
		"an edge over a quarter of the globe long is rejected": {
			[]airspace.Position{corner, position(t, 60, 40)},
			"edge at index 0: points are over a quarter of the globe apart",
		},
		"an edge that could pass 85° is rejected": {
			[]airspace.Position{corner, position(t, -100, 84.9), position(t, -99, 84.9)},
			"edge at index 0: could reach 107.52° of latitude, over the maximum of 85°",
		},
		"an edge across the equator is rejected": {
			[]airspace.Position{position(t, -100, 1), position(t, -99, 1), position(t, -99, -1)},
			"edge at index 1: crosses the equator",
		},
		"a ring round a pole is rejected": {
			[]airspace.Position{
				position(t, 0, 70), position(t, 60, 70), position(t, 120, 70),
				position(t, 180, 70), position(t, -120, 70), position(t, -60, 70),
			},
			"ring goes round a pole",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewCurvedRing(greatCirclesBetween(tc.corners), defaultLimits())

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAcceptsARingWithAnEdgeOnTheEquator(t *testing.T) {
	for name, latitude := range map[string]airspace.Latitude{
		"a ring to its north is accepted": 1, "a ring to its south is accepted": -1,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := greatCircleRing(t, []airspace.Position{
				position(t, -100, 0), position(t, -99, 0), position(t, -99, latitude),
			}).Grown()

			require.NoError(t, err)
		})
	}
}

func TestRejectsARingOfMoreSegmentsThanItMayHavePositions(t *testing.T) {
	edges := greatCirclesBetween(greatCircleRings(t)["a TFR on Guam"])

	_, err := airspace.NewCurvedRing(edges, airspace.BoundarySizeLimits{PositionsPerRing: 14})
	require.NoError(t, err)

	_, err = airspace.NewCurvedRing(edges, airspace.BoundarySizeLimits{PositionsPerRing: 13})
	require.EqualError(t, err, "cuts into 14 segments, over the size limit of 13 positions")
}

func TestRejectsARingThatCrossesItself(t *testing.T) {
	bowTie := greatCircleRing(t, []airspace.Position{
		position(t, -78, 38), position(t, -76, 40), position(t, -76, 38), position(t, -78, 40),
	})

	_, err := bowTie.Grown()
	require.ErrorContains(t, err, "lateral boundary has no well-defined inside: ")

	_, err = bowTie.Inscribed()
	require.ErrorContains(t, err, "lateral boundary has no well-defined inside: ")
}

func greatCirclesBetween(corners []airspace.Position) []airspace.Edge {
	var edges []airspace.Edge
	for _, corner := range corners {
		edges = append(edges, airspace.GreatCircleFrom(corner))
	}
	return edges
}

func greatCircleRing(t *testing.T, corners []airspace.Position) airspace.CurvedRing {
	t.Helper()
	ring, err := airspace.NewCurvedRing(greatCirclesBetween(corners), defaultLimits())
	require.NoError(t, err)
	return ring
}

func bothWindings(rings map[string][]airspace.Position) map[string][]airspace.Position {
	both := make(map[string][]airspace.Position)
	for name, corners := range rings {
		backwards := slices.Clone(corners)
		slices.Reverse(backwards)
		both[name], both[name+", the other way round"] = corners, backwards
	}
	return both
}

func trueRing(t *testing.T, corners []airspace.Position) []geom.XY {
	t.Helper()
	var ring []geom.XY
	for i, from := range corners {
		ring = append(ring, trueGreatCircle(t, from, corners[(i+1)%len(corners)])...)
	}
	return append(ring, ring[0])
}

// trueGreatCircle steps along a geodesic too finely for the steps to matter, up to its end.
func trueGreatCircle(t *testing.T, from, to airspace.Position) []geom.XY {
	t.Helper()
	const stepMeters = 400

	azimuth, meters, err := geodesic.Between(pointAt(from), pointAt(to))
	require.NoError(t, err)

	var path []geom.XY
	for along := 0.0; along < meters; along += stepMeters {
		at, _ := geodesic.Travel(pointAt(from), azimuth, along)
		path = append(path, geom.XY{X: at.Longitude, Y: at.Latitude})
	}
	return path
}

// ringOf takes a boundary's only ring, with points between its corners.
func ringOf(t *testing.T, boundary airspace.LateralBoundary) []geom.XY {
	t.Helper()
	require.Equal(t, 1, len(boundary.Polygons()), "polygons")
	require.Equal(t, 1, len(boundary.Polygons()[0]), "rings")

	var ring []geom.XY
	for _, point := range pointsAlong(boundary.Polygons()[0][0]) {
		ring = append(ring, geom.XY{X: point.Longitude, Y: point.Latitude})
	}
	return append(ring, ring[0])
}

// metersOutside is the farthest that a ring reaches outside all of some others.
func metersOutside(t *testing.T, ring []geom.XY, others ...[]geom.XY) float64 {
	t.Helper()
	var farthest float64
	for _, corner := range ring {
		nearest := math.Inf(1)
		for _, other := range others {
			nearest = min(nearest, metersFrom(t, corner, other))
		}
		farthest = max(farthest, nearest)
	}
	return farthest
}

func metersFrom(t *testing.T, point geom.XY, ring []geom.XY) float64 {
	t.Helper()
	if isWithin(point, ring) {
		return 0
	}
	_, meters, err := geodesic.Between(
		geodesic.Point{Longitude: point.X, Latitude: point.Y}, nearestOn(ring, point))
	require.NoError(t, err)
	return meters
}

// isWithin counts the edges due east of a point, which are odd in number from inside a ring.
func isWithin(point geom.XY, ring []geom.XY) bool {
	within := false
	for i, end := range ring[1:] {
		start := ring[i]
		spansLatitude := (start.Y > point.Y) != (end.Y > point.Y)
		if spansLatitude &&
			point.X < start.X+(point.Y-start.Y)/(end.Y-start.Y)*(end.X-start.X) {
			within = !within
		}
	}
	return within
}

// nearestOn takes the ground near the point as flat.
func nearestOn(ring []geom.XY, point geom.XY) geodesic.Point {
	longitudeScale := math.Cos(point.Y * math.Pi / 180)
	offset := func(corner geom.XY) geom.XY {
		return geom.XY{X: (corner.X - point.X) * longitudeScale, Y: corner.Y - point.Y}
	}

	nearest := geom.XY{X: math.Inf(1)}
	for i := range len(ring) - 1 {
		start, end := offset(ring[i]), offset(ring[i+1])
		edge := end.Sub(start)
		if edge == (geom.XY{}) {
			continue
		}
		along := min(1, max(0, -start.Dot(edge)/edge.Dot(edge)))
		if closest := start.Add(edge.Scale(along)); closest.Length() < nearest.Length() {
			nearest = closest
		}
	}
	return geodesic.Point{Longitude: point.X + nearest.X/longitudeScale, Latitude: point.Y + nearest.Y}
}

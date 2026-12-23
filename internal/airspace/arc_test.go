package airspace_test

import (
	"math"
	"testing"

	"github.com/peterstace/simplefeatures/geom"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/geodesic"
)

// arcedCorner starts an arc when it has a turn: 1 clockwise, -1 counterclockwise.
type arcedCorner struct {
	from, center airspace.Position
	radius       airspace.NauticalMiles
	turn         float64
}

// arcedRings are as a source publishes them, so most of their corners miss their arcs.
func arcedRings(t *testing.T) map[string][]arcedCorner {
	t.Helper()
	center := position(t, -97.4, 25.99)
	at := func(radius airspace.NauticalMiles, azimuth float64) airspace.Position {
		return onCircle(t, center, radius, azimuth)
	}
	bowingOut := func(start, end airspace.NauticalMiles) []arcedCorner {
		return []arcedCorner{
			{at(start, 300), center, 1, 1}, {from: at(end, 60)}, {from: at(1.5, 120)}, {from: at(1.5, 240)},
		}
	}
	bowingIn := func(start, end airspace.NauticalMiles) []arcedCorner {
		return []arcedCorner{
			{at(start, 60), center, 1, -1}, {from: at(end, 300)}, {from: at(1.5, 285)}, {from: at(2, 0)}, {from: at(1.5, 75)},
		}
	}

	return map[string][]arcedCorner{
		"bowing out, with its ends on it":        bowingOut(1, 1),
		"bowing out, with its ends outside it":   bowingOut(1.08, 1.05),
		"bowing out, with its ends inside it":    bowingOut(0.92, 0.95),
		"bowing out, with an end on either side": bowingOut(0.92, 1.08),
		"bowing in, with its ends on it":         bowingIn(1, 1),
		"bowing in, with its ends outside it":    bowingIn(1.08, 1.05),
		"bowing in, with its ends inside it":     bowingIn(0.92, 0.95),
		"bowing in, with an end on either side":  bowingIn(1.08, 0.92),
		"a band between two arcs": {
			{at(2, 300), center, 2, 1}, {from: at(2, 60)}, {at(1.6, 60), center, 1.6, -1}, {from: at(1.6, 300)},
		},
		"over 3°, with an end far off on either side": {
			{at(3.247, 30), center, 3, 1}, {from: at(2.753, 33)}, {from: at(6, 34)}, {from: at(6, 29)},
		},
	}
}

func TestGrowsARingWithAnArcToHoldAllOfTheTrueOne(t *testing.T) {
	for name, corners := range bothWaysRound(arcedRings(t)) {
		t.Run(name, func(t *testing.T) {
			truth := trueArcedRing(t, corners)

			grown, err := arcedRing(t, corners).Grown()

			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, truth, ringOf(t, grown)), touchingTruth)
			require.LessOrEqual(t, metersOutside(t, ringOf(t, grown), truth), maxDeviation+touchingTruth)
		})
	}
}

func TestInscribesARingWithAnArcWithinTheTrueOne(t *testing.T) {
	for name, corners := range bothWaysRound(arcedRings(t)) {
		t.Run(name, func(t *testing.T) {
			truth := trueArcedRing(t, corners)

			inscribed, err := arcedRing(t, corners).Inscribed()

			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, ringOf(t, inscribed), truth), touchingTruth)
			require.LessOrEqual(t, metersOutside(t, truth, ringOf(t, inscribed)), maxDeviation+touchingTruth)
		})
	}
}

func bothWaysRound(rings map[string][]arcedCorner) map[string][]arcedCorner {
	both := make(map[string][]arcedCorner)
	for name, corners := range rings {
		backwards := make([]arcedCorner, len(corners))
		for i, corner := range corners {
			next := corners[(i+1)%len(corners)]
			backwards[len(corners)-1-i] = arcedCorner{next.from, corner.center, corner.radius, -corner.turn}
		}
		both[name], both[name+", the other way round"] = corners, backwards
	}
	return both
}

// The way in crosses the circle before it reaches their corner, 0.07 NM inside. The area is
// all of the circle's sector and all of the way in.
func TestJoinsACircleToAWayInThatCrossesIt(t *testing.T) {
	center := position(t, -97.4, 25.99)
	start, end := onCircle(t, center, 0.93, 30), onCircle(t, center, 0.93, 330)
	farWest, farEast := onCircle(t, center, 2, 340), onCircle(t, center, 2, 20)
	keyhole := arcedRing(t, []arcedCorner{{start, center, 1, 1}, {from: end}, {from: farWest}, {from: farEast}})

	sector := trueArcedRing(t, []arcedCorner{
		{onCircle(t, center, 1, 30), center, 1, 1}, {from: onCircle(t, center, 1, 330)}, {from: center},
	})
	wayIn := trueRing(t, []airspace.Position{center, end, farWest, farEast, start})

	grown, err := keyhole.Grown()
	require.NoError(t, err)
	require.LessOrEqual(t, metersOutside(t, sector, ringOf(t, grown)), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, wayIn, ringOf(t, grown)), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, ringOf(t, grown), sector, wayIn), maxDeviation+touchingTruth)

	inscribed, err := keyhole.Inscribed()
	require.NoError(t, err)
	require.LessOrEqual(t, metersOutside(t, ringOf(t, inscribed), sector, wayIn), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, sector, ringOf(t, inscribed)), maxDeviation+touchingTruth)
	require.LessOrEqual(t, metersOutside(t, wayIn, ringOf(t, inscribed)), maxDeviation+touchingTruth)
}

// The area lies outside the circle, and the edge from the arc's end, 0.08 NM inside, crosses
// the circle again. Whether the loop between them is in the area is unclear.
func TestGrowsARingByTheLoopAtACornerThatItsArcMisses(t *testing.T) {
	ring := loopedRing(t)

	grown, err := arcedRing(t, ring).Grown()
	require.NoError(t, err)
	inscribed, err := arcedRing(t, ring).Inscribed()
	require.NoError(t, err)

	truth := trueArcedRing(t, ring)
	loop, rest := splitWithin(t, truth, ring[1].from, 0.09)
	require.LessOrEqual(t, metersOutside(t, loop, ringOf(t, grown)), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, rest, ringOf(t, grown)), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, ringOf(t, grown), truth), maxDeviation+touchingTruth)
	require.LessOrEqual(t, metersOutside(t, ringOf(t, inscribed), truth), touchingTruth)
	require.LessOrEqual(t, metersOutside(t, rest, ringOf(t, inscribed)), maxDeviation+touchingTruth)
	require.Greater(t, metersOutside(t, loop, ringOf(t, inscribed)), 0.07*metersPerNauticalMile)
}

func loopedRing(t *testing.T) []arcedCorner {
	t.Helper()
	center := position(t, -97.4, 25.99)
	return []arcedCorner{
		{onCircle(t, center, 1, 60), center, 1, -1},
		{from: onCircle(t, center, 0.92, 300)},
		{from: onCircle(t, center, 2.5, 315)},
		{from: onCircle(t, center, 2.5, 45)},
	}
}

func splitWithin(
	t *testing.T, ring []geom.XY, of airspace.Position, radius airspace.NauticalMiles,
) (near, far []geom.XY) {
	t.Helper()
	for _, xy := range ring {
		_, meters, err := geodesic.Between(
			pointAt(of), geodesic.Point{Longitude: xy.X, Latitude: xy.Y})
		require.NoError(t, err)
		if meters <= float64(radius)*metersPerNauticalMile {
			near = append(near, xy)
		} else {
			far = append(far, xy)
		}
	}
	return near, far
}

// Each straight edge runs back over the line that joins the arc to their corner, so the ring
// folds flat there.
func TestJoinsAnArcToEdgesTowardItsCenter(t *testing.T) {
	center := position(t, -97.4, 25.99)
	for name, start := range map[string]float64{"due north": 0, "northeast": 45, "due east": 90} {
		t.Run(name, func(t *testing.T) {
			ring := arcedRing(t, []arcedCorner{
				{onCircle(t, center, 1.08, start), center, 1, 1},
				{from: onCircle(t, center, 1.05, start+90)},
				{from: center},
			})
			sector := trueArcedRing(t, []arcedCorner{
				{onCircle(t, center, 1, start), center, 1, 1},
				{from: onCircle(t, center, 1, start+90)},
				{from: center},
			})

			grown, err := ring.Grown()
			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, sector, ringOf(t, grown)), touchingTruth)

			inscribed, err := ring.Inscribed()
			require.NoError(t, err)
			require.LessOrEqual(t, metersOutside(t, ringOf(t, inscribed), sector), touchingTruth)
			require.LessOrEqual(t, metersOutside(t, sector, ringOf(t, inscribed)), maxDeviation+touchingTruth)
		})
	}
}

func TestRejectsAnArcItCannotDensify(t *testing.T) {
	center := position(t, -100, 40)
	north, east := onCircle(t, center, 5, 0), onCircle(t, center, 5, 90)

	for name, tc := range map[string]struct {
		arc     airspace.Edge
		to      airspace.Position
		message string
	}{
		"an arc to its own start is rejected": {
			airspace.ClockwiseArcFrom(east, center, 5), east,
			"starts and ends at " + east.String(),
		},
		"a radius out of range is rejected": {
			airspace.ClockwiseArcFrom(north, center, 0), east,
			"radius of 0 NM is outside 0.01 to 250 NM",
		},
		"a center over a quarter of the globe away is rejected": {
			airspace.ClockwiseArcFrom(north, position(t, 80, 40), 5), east,
			"points are over a quarter of the globe apart",
		},
		"a radius that misses an end by over 0.25 NM is rejected": {
			airspace.ClockwiseArcFrom(onCircle(t, center, 5.251, 0), center, 5), east,
			"radius of 5 NM misses an end by 0.251 NM, over the maximum of 0.25 NM",
		},
		"a radius that misses an end by over a tenth of itself is rejected": {
			airspace.ClockwiseArcFrom(
				onCircle(t, center, 1, 0), center, 1), onCircle(t, center, 0.89, 90),
			"radius of 1 NM misses an end by 0.11 NM, over the maximum of 0.1 NM",
		},
		"an arc between ends in one direction from its center is rejected": {
			airspace.ClockwiseArcFrom(north, center, 5), onCircle(t, center, 5.1, 0),
			"could be no arc or a whole circle: its ends lie within 0.5 m of one direction from its center",
		},
		"an arc that ends within 0.5 m of its start, across due south, is rejected": {
			airspace.ClockwiseArcFrom(onCircle(t, center, 5, 179.999), center, 5), onCircle(t, center, 5, -179.999),
			"could be no arc or a whole circle: its ends lie within 0.5 m of one direction from its center",
		},
		"an arc that could pass 85° is rejected": {
			airspace.ClockwiseArcFrom(
				position(t, -100, 84.92), position(t, -100, 84.97), 3), position(t, -99.4, 84.97),
			"could reach 85.02° of latitude, over the maximum of 85°",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewCurvedRing(
				[]airspace.Edge{tc.arc, airspace.GreatCircleFrom(tc.to)}, defaultLimits())

			require.EqualError(t, err, "edge at index 0: "+tc.message)
		})
	}
}

func TestAcceptsAnArcWhoseRadiusMissesByTheMaximum(t *testing.T) {
	center := position(t, -100, 40)

	_, err := airspace.NewCurvedRing([]airspace.Edge{
		airspace.ClockwiseArcFrom(onCircle(t, center, 5.2502, 0), center, 5),
		airspace.GreatCircleFrom(onCircle(t, center, 4.7498, 90)),
	}, defaultLimits())

	require.NoError(t, err)
}

func TestCutsAnArcInTwoAtTheAntimeridian(t *testing.T) {
	inOnePiece := []arcedCorner{
		{position(t, 169.9, 51.9), position(t, 170.05, 51.9), 5.5736, 1}, {from: position(t, 170.2, 51.9)},
	}
	acrossTheAntimeridian := []arcedCorner{
		{position(t, 179.9, 51.9), position(t, -179.95, 51.9), 5.5736, 1}, {from: position(t, -179.8, 51.9)},
	}

	whole, err := arcedRing(t, inOnePiece).Grown()
	require.NoError(t, err)
	cut, err := arcedRing(t, acrossTheAntimeridian).Grown()
	require.NoError(t, err)

	require.Len(t, cut.Polygons(), 2)
	require.InDelta(t, squareDegrees(whole), squareDegrees(cut), 1e-10)
}

func squareDegrees(boundary airspace.LateralBoundary) float64 {
	var area float64
	for _, polygon := range boundary.Polygons() {
		for i, to := range polygon[0][1:] {
			from := polygon[0][i]
			area += float64(from.Longitude())*float64(to.Latitude()) -
				float64(to.Longitude())*float64(from.Latitude())
		}
	}
	return area / 2
}

func arcedRing(t *testing.T, corners []arcedCorner) airspace.CurvedRing {
	t.Helper()
	ring, err := airspace.NewCurvedRing(edgesFrom(corners), defaultLimits())
	require.NoError(t, err)
	return ring
}

func edgesFrom(corners []arcedCorner) []airspace.Edge {
	var edges []airspace.Edge
	for _, corner := range corners {
		switch corner.turn {
		case 1:
			edges = append(edges, airspace.ClockwiseArcFrom(corner.from, corner.center, corner.radius))
		case -1:
			edges = append(edges, airspace.CounterclockwiseArcFrom(corner.from, corner.center, corner.radius))
		default:
			edges = append(edges, airspace.GreatCircleFrom(corner.from))
		}
	}
	return edges
}

func trueArcedRing(t *testing.T, corners []arcedCorner) []geom.XY {
	t.Helper()
	var ring []geom.XY
	for i, corner := range corners {
		next := corners[(i+1)%len(corners)].from
		if corner.turn == 0 {
			ring = append(ring, trueGreatCircle(t, corner.from, next)...)
			continue
		}
		ring = append(ring, geom.XY{
			X: float64(corner.from.Longitude()), Y: float64(corner.from.Latitude()),
		})
		ring = append(ring, trueArc(t, corner, next)...)
	}
	return append(ring, ring[0])
}

// trueArc runs at its radius between the directions of its ends.
func trueArc(t *testing.T, corner arcedCorner, to airspace.Position) []geom.XY {
	t.Helper()
	startAzimuth, _, err := geodesic.Between(pointAt(corner.center), pointAt(corner.from))
	require.NoError(t, err)
	endAzimuth, _, err := geodesic.Between(pointAt(corner.center), pointAt(to))
	require.NoError(t, err)
	sweep := math.Mod(corner.turn*(endAzimuth-startAzimuth)+2*math.Pi, 2*math.Pi)

	var path []geom.XY
	steps := stepsRound(corner.radius, sweep)
	for i := range steps + 1 {
		azimuth := startAzimuth + corner.turn*sweep*float64(i)/float64(steps)
		at, _ := geodesic.Travel(
			pointAt(corner.center), azimuth, float64(corner.radius)*metersPerNauticalMile)
		path = append(path, geom.XY{X: at.Longitude, Y: at.Latitude})
	}
	return path
}

// stepsRound keeps an arc's height over its chords, s²/8r, within half of touchingTruth.
func stepsRound(radius airspace.NauticalMiles, sweep float64) int {
	meters := float64(radius) * metersPerNauticalMile
	return int(sweep*meters/math.Sqrt(8*meters*touchingTruth/2)) + 1
}

func onCircle(
	t *testing.T, center airspace.Position, radius airspace.NauticalMiles, azimuthDegrees float64,
) airspace.Position {
	t.Helper()
	at, _ := geodesic.Travel(
		pointAt(center), azimuthDegrees*math.Pi/180, float64(radius)*metersPerNauticalMile)
	return position(t, airspace.Longitude(at.Longitude), airspace.Latitude(at.Latitude))
}

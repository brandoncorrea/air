package airspace_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

// About 0.1 mm on the ground.
const coordinateTolerance = 1e-9

// The coordinates come from GeographicLib 2.1, cut at the antimeridian by Shapely 2.2.
func TestCutsACircleInTwoAtTheAntimeridian(t *testing.T) {
	for name, tc := range map[string]struct {
		center airspace.Longitude
		pieces []airspace.Polygon
	}{
		"a circle centered west of it is cut": {179.9999, []airspace.Polygon{
			{ring(t,
				180.0000000000, 51.9001523292,
				179.9999000000, 51.9001664488,
				179.9997832567, 51.9001499651,
				179.9996896360, 51.9001037789,
				179.9996376808, 51.9000370380,
				179.9996376812, 51.8999629614,
				179.9996896370, 51.8998962207,
				179.9997832574, 51.8998500348,
				179.9999000000, 51.8998335512,
				180.0000000000, 51.8998476708,
				180.0000000000, 51.9001523292,
			)},
			{ring(t,
				-179.9999832567, 51.9001499651,
				-180.0000000000, 51.9001523292,
				-180.0000000000, 51.8998476708,
				-179.9999832574, 51.8998500348,
				-179.9998896370, 51.8998962207,
				-179.9998376812, 51.8999629614,
				-179.9998376808, 51.9000370380,
				-179.9998896360, 51.9001037789,
				-179.9999832567, 51.9001499651,
			)},
		}},
		"a circle centered east of it is cut": {-179.9999, []airspace.Polygon{
			{ring(t,
				179.9999832574, 51.8998500348,
				180.0000000000, 51.8998476708,
				180.0000000000, 51.9001523292,
				179.9999832567, 51.9001499651,
				179.9998896360, 51.9001037789,
				179.9998376808, 51.9000370380,
				179.9998376812, 51.8999629614,
				179.9998896370, 51.8998962207,
				179.9999832574, 51.8998500348,
			)},
			{ring(t,
				-179.9997832567, 51.9001499651,
				-179.9999000000, 51.9001664488,
				-180.0000000000, 51.9001523292,
				-180.0000000000, 51.8998476708,
				-179.9999000000, 51.8998335512,
				-179.9997832574, 51.8998500348,
				-179.9996896370, 51.8998962207,
				-179.9996376812, 51.8999629614,
				-179.9996376808, 51.9000370380,
				-179.9996896360, 51.9001037789,
				-179.9997832567, 51.9001499651,
			)},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			circle, err := airspace.NewCircle(position(t, tc.center, 51.9), 0.01, defaultLimits())
			require.NoError(t, err)

			inscribed, err := circle.Inscribed()

			require.NoError(t, err)
			requireSamePolygons(t, tc.pieces, inscribed.Polygons())
		})
	}
}

// The northern edge bows north, so it's grown to where its tangents meet. The southern one
// bows inward, so its chord holds all of the area.
func TestCutsARingInTwoAtTheAntimeridian(t *testing.T) {
	acrossTheAntimeridian := greatCircleRing(t, []airspace.Position{
		position(t, 179.98, 51.9), position(t, -179.99, 51.9),
		position(t, -179.99, 51.91), position(t, 179.98, 51.91),
	})

	grown, err := acrossTheAntimeridian.Grown()

	require.NoError(t, err)
	requireSamePolygons(t, []airspace.Polygon{
		{ring(t,
			179.98, 51.9, 180, 51.9, 180, 51.91000127436289,
			179.995, 51.910001911544335, 179.98, 51.91, 179.98, 51.9)},
		{ring(t,
			-179.99, 51.91, -180, 51.91000127436289, -180, 51.9, -179.99, 51.9, -179.99, 51.91)},
	}, grown.Polygons())
}

func TestRejectsARingThatOverrunsAWholeTurn(t *testing.T) {
	bandTo := func(eastEnd airspace.Longitude) airspace.CurvedRing {
		var south, north []airspace.Position
		for longitude := airspace.Longitude(-180); longitude < 180; longitude += 10 {
			south = append(south, position(t, longitude, 1))
			north = append(north, position(t, longitude, 2))
		}
		south = append(south, position(t, eastEnd, 3), position(t, eastEnd, 4))
		slices.Reverse(north)
		return greatCircleRing(t, append(south, north...))
	}

	_, err := bandTo(180).Grown()
	require.NoError(t, err)

	_, err = bandTo(-179).Grown()
	require.EqualError(t, err, "boundary spans 361° of longitude, over the whole way round")
}

func requireSamePolygons(t *testing.T, expected, actual []airspace.Polygon) {
	t.Helper()
	require.Len(t, actual, len(expected))
	for i, polygon := range expected {
		require.Len(t, actual[i], len(polygon))
		for j, ring := range polygon {
			requireSameRing(t, ring, actual[i][j])
		}
	}
}

func requireSameRing(t *testing.T, expected, actual airspace.LinearRing) {
	t.Helper()
	require.Len(t, actual, len(expected))
	for i, position := range expected {
		require.InDelta(t,
			float64(position.Longitude()), float64(actual[i].Longitude()), coordinateTolerance)
		require.InDelta(t,
			float64(position.Latitude()), float64(actual[i].Latitude()), coordinateTolerance)
	}
}

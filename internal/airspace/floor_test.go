package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestAFloorKeepsItsAltitudeAndWhetherItIncludesIt(t *testing.T) {
	for name, inclusivity := range map[string]airspace.Inclusivity{
		"at and above":               airspace.Inclusive,
		"above but not including it": airspace.Exclusive,
	} {
		t.Run(name, func(t *testing.T) {
			floor := newFloor(t, feetMSL(t, 0), inclusivity)

			altitude, isAtAltitude := floor.Altitude()
			require.True(t, isAtAltitude)
			require.Equal(t, feetMSL(t, 0), altitude)

			got, hasInclusivity := floor.Inclusivity()
			require.True(t, hasInclusivity)
			require.Equal(t, inclusivity, got)
			require.False(t, floor.IsSurface())
		})
	}
}

func TestTheSurfaceIsNotAnAltitude(t *testing.T) {
	surface := airspace.Surface()

	_, isAtAltitude := surface.Altitude()
	require.False(t, isAtAltitude)
	_, hasInclusivity := surface.Inclusivity()
	require.False(t, hasInclusivity)
	require.True(t, surface.IsSurface())
}

func TestAFloorZeroFeetAboveTheGroundIsTheSurface(t *testing.T) {
	require.Equal(t, airspace.Surface(), newFloor(t, feetAGL(t, 0), airspace.Inclusive))
	require.Equal(t, airspace.Surface(), newFloor(t, feetAGL(t, 0), airspace.Exclusive))
}

func TestAFloorNobodySetIsNeitherAnAltitudeNorTheSurface(t *testing.T) {
	unset := airspace.Floor{}

	_, isAtAltitude := unset.Altitude()
	require.False(t, isAtAltitude)
	_, hasInclusivity := unset.Inclusivity()
	require.False(t, hasInclusivity)
	require.False(t, unset.IsSurface())
}

func TestAFloorWithoutAnAltitudeIsRejected(t *testing.T) {
	_, err := airspace.NewFloor(airspace.Altitude{}, airspace.Inclusive)

	require.EqualError(t, err, "floor has no altitude")
}

func newFloor(
	t *testing.T, altitude airspace.Altitude, inclusivity airspace.Inclusivity,
) airspace.Floor {
	t.Helper()
	floor, err := airspace.NewFloor(altitude, inclusivity)
	require.NoError(t, err)
	return floor
}

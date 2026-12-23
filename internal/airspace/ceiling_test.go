package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestACeilingKeepsItsAltitudeAndWhetherItIncludesIt(t *testing.T) {
	for name, inclusivity := range map[string]airspace.Inclusivity{
		"to and including":     airspace.Inclusive,
		"to but not including": airspace.Exclusive,
	} {
		t.Run(name, func(t *testing.T) {
			ceiling := newCeiling(t, flightLevel(t, 180), inclusivity)

			altitude, isAtAltitude := ceiling.Altitude()
			require.True(t, isAtAltitude)
			require.Equal(t, flightLevel(t, 180), altitude)

			got, hasInclusivity := ceiling.Inclusivity()
			require.True(t, hasInclusivity)
			require.Equal(t, inclusivity, got)
			require.False(t, ceiling.IsUnlimited())
			require.False(t, isUnspecified(ceiling))
		})
	}
}

func TestAnUnlimitedCeilingIsNotAnAltitude(t *testing.T) {
	ceiling := airspace.UnlimitedCeiling()

	_, isAtAltitude := ceiling.Altitude()
	require.False(t, isAtAltitude)
	_, hasInclusivity := ceiling.Inclusivity()
	require.False(t, hasInclusivity)
	require.True(t, ceiling.IsUnlimited())
	require.False(t, isUnspecified(ceiling))
}

func TestAnUnspecifiedCeilingSaysWhyAndIsNeitherAnAltitudeNorUnlimited(t *testing.T) {
	ceiling, err := airspace.UnspecifiedCeiling("published as and above")
	require.NoError(t, err)

	reason, isUnspecified := ceiling.UnspecifiedReason()
	require.True(t, isUnspecified)
	require.Equal(t, "published as and above", reason)

	_, isAtAltitude := ceiling.Altitude()
	require.False(t, isAtAltitude)
	_, hasInclusivity := ceiling.Inclusivity()
	require.False(t, hasInclusivity)
	require.False(t, ceiling.IsUnlimited())
}

func TestACeilingThatCannotBeRightIsRejected(t *testing.T) {
	_, err := airspace.NewCeiling(airspace.Altitude{}, airspace.Inclusive)
	require.EqualError(t, err, "ceiling has no altitude")

	_, err = airspace.NewCeiling(feetAGL(t, 0), airspace.Inclusive)
	require.EqualError(t, err, "ceiling is at the surface, which leaves no airspace")

	_, err = airspace.UnspecifiedCeiling(" ")
	require.EqualError(t, err, "unspecified ceiling has no reason")
}

func isUnspecified(ceiling airspace.Ceiling) bool {
	_, isUnspecified := ceiling.UnspecifiedReason()
	return isUnspecified
}

func newCeiling(
	t *testing.T, altitude airspace.Altitude, inclusivity airspace.Inclusivity,
) airspace.Ceiling {
	t.Helper()
	ceiling, err := airspace.NewCeiling(altitude, inclusivity)
	require.NoError(t, err)
	return ceiling
}

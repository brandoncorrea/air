package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestAnAltitudeKeepsItsValueUnitAndReference(t *testing.T) {
	for name, tc := range map[string]struct {
		altitude  airspace.Altitude
		value     int
		unit      airspace.Unit
		reference airspace.Reference
	}{
		"feet above mean sea level":           {feetMSL(t, 18_000), 18_000, airspace.Feet, airspace.MeanSeaLevel},
		"feet above ground level":             {feetAGL(t, 700), 700, airspace.Feet, airspace.GroundLevel},
		"a flight level, in hundreds of feet": {flightLevel(t, 180), 180, airspace.HundredsOfFeet, airspace.StandardPressure},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.value, tc.altitude.Value())
			require.Equal(t, tc.unit, tc.altitude.Unit())
			require.Equal(t, tc.reference, tc.altitude.Reference())
		})
	}
}

func TestRejectsAnAltitudeOutOfRange(t *testing.T) {
	for name, tc := range map[string]struct {
		newAltitude func(int) (airspace.Altitude, error)
		value       int
		message     string
	}{
		"below the ground": {
			airspace.FeetAGL, -1, "-1 ft AGL is below the ground",
		},
		"below the lowest land on earth": {
			airspace.FeetMSL, -1501, "-1501 ft MSL is below -1500 ft MSL, lower than any land",
		},
		"a flight level of zero": {
			airspace.FlightLevel, 0, "flight level 0 is not above zero",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.newAltitude(tc.value)

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAcceptsAnAltitudeAtTheEndOfItsRange(t *testing.T) {
	for name, tc := range map[string]struct {
		newAltitude func(int) (airspace.Altitude, error)
		value       int
	}{
		"at the ground":                    {airspace.FeetAGL, 0},
		"just below the lowest land":       {airspace.FeetMSL, -1500},
		"the lowest flight level possible": {airspace.FlightLevel, 1},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.newAltitude(tc.value)

			require.NoError(t, err)
		})
	}
}

func TestAnAltitudeNobodySetDoesNotReadAsOne(t *testing.T) {
	unset := airspace.Altitude{}

	require.Equal(t, "no altitude", unset.String())
	require.NotContains(t, []airspace.Unit{airspace.Feet, airspace.HundredsOfFeet}, unset.Unit())
}

func feetMSL(t *testing.T, feet int) airspace.Altitude {
	t.Helper()
	altitude, err := airspace.FeetMSL(feet)
	require.NoError(t, err)
	return altitude
}

func feetAGL(t *testing.T, feet int) airspace.Altitude {
	t.Helper()
	altitude, err := airspace.FeetAGL(feet)
	require.NoError(t, err)
	return altitude
}

func flightLevel(t *testing.T, level int) airspace.Altitude {
	t.Helper()
	altitude, err := airspace.FlightLevel(level)
	require.NoError(t, err)
	return altitude
}

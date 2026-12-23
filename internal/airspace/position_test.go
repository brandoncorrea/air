package airspace_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestRejectsAPositionOutOfRange(t *testing.T) {
	for name, tc := range map[string]struct {
		longitude airspace.Longitude
		latitude  airspace.Latitude
		message   string
	}{
		"a longitude east of 180° is rejected":        {180.000001, 0, "longitude 180.000001 is outside ±180°"},
		"a longitude west of -180° is rejected":       {-180.000001, 0, "longitude -180.000001 is outside ±180°"},
		"a latitude north of 90° is rejected":         {0, 90.000001, "latitude 90.000001 is outside ±90°"},
		"a latitude south of -90° is rejected":        {0, -90.000001, "latitude -90.000001 is outside ±90°"},
		"a longitude that isn't a number is rejected": {airspace.Longitude(math.NaN()), 0, "longitude NaN is outside ±180°"},
		"a latitude that isn't a number is rejected":  {0, airspace.Latitude(math.NaN()), "latitude NaN is outside ±90°"},
		"both are named when both are out of range": {
			181, 91, "longitude 181 is outside ±180°\nlatitude 91 is outside ±90°",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewPosition(tc.longitude, tc.latitude)

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAcceptsAPositionAtTheEndsOfTheRange(t *testing.T) {
	_, err := airspace.NewPosition(180, 90)
	require.NoError(t, err)

	_, err = airspace.NewPosition(-180, -90)
	require.NoError(t, err)
}

// Both values lie within ±90°, so no range check would catch them swapped.
func TestKeepsAPositionsLongitudeAndLatitudeApart(t *testing.T) {
	washington, err := airspace.NewPosition(-77.0365, 38.8977)

	require.NoError(t, err)
	require.Equal(t, airspace.Longitude(-77.0365), washington.Longitude())
	require.Equal(t, airspace.Latitude(38.8977), washington.Latitude())
}

package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestVerticalLimitsKeepTheirFloorAndCeilingAsPublished(t *testing.T) {
	floor := newFloor(t, feetAGL(t, 700), airspace.Inclusive)
	ceiling := newCeiling(t, feetMSL(t, 18_000), airspace.Exclusive)

	limits, err := airspace.NewVerticalLimits(floor, ceiling)

	require.NoError(t, err)
	require.Equal(t, floor, limits.Floor())
	require.Equal(t, ceiling, limits.Ceiling())
}

func TestVerticalLimitsWithoutAFloorAndACeilingAreRejected(t *testing.T) {
	_, err := airspace.NewVerticalLimits(airspace.Floor{}, airspace.Ceiling{})

	require.EqualError(t, err, "vertical limits have no floor\nvertical limits have no ceiling")
}

func TestVerticalLimitsThatLeaveNoAirspaceAreRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		floor   airspace.Floor
		ceiling airspace.Ceiling
		message string
	}{
		"a floor above its ceiling in feet MSL": {
			newFloor(t, feetMSL(t, 5001), airspace.Inclusive),
			newCeiling(t, feetMSL(t, 5000), airspace.Inclusive),
			"floor 5001 ft MSL is above ceiling 5000 ft MSL",
		},
		"a floor above its ceiling in feet AGL": {
			newFloor(t, feetAGL(t, 1200), airspace.Inclusive),
			newCeiling(t, feetAGL(t, 700), airspace.Inclusive),
			"floor 1200 ft AGL is above ceiling 700 ft AGL",
		},
		"a floor above its ceiling in flight levels": {
			newFloor(t, flightLevel(t, 180), airspace.Inclusive),
			newCeiling(t, flightLevel(t, 50), airspace.Inclusive),
			"floor FL180 is above ceiling FL050",
		},
		"a floor that excludes the altitude its ceiling is at": {
			newFloor(t, feetMSL(t, 5000), airspace.Exclusive),
			newCeiling(t, feetMSL(t, 5000), airspace.Inclusive),
			"floor and ceiling are both at 5000 ft MSL, and don't both include it",
		},
		"a ceiling that excludes the altitude its floor is at": {
			newFloor(t, feetMSL(t, 5000), airspace.Inclusive),
			newCeiling(t, feetMSL(t, 5000), airspace.Exclusive),
			"floor and ceiling are both at 5000 ft MSL, and don't both include it",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewVerticalLimits(tc.floor, tc.ceiling)

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAcceptsAFloorNotKnownToBeAboveItsCeiling(t *testing.T) {
	for name, tc := range map[string]struct {
		floor   airspace.Floor
		ceiling airspace.Ceiling
	}{
		"feet AGL aren't compared with feet MSL": {
			newFloor(t, feetAGL(t, 1200), airspace.Inclusive),
			newCeiling(t, feetMSL(t, 700), airspace.Inclusive),
		},
		"feet MSL aren't compared with a flight level": {
			newFloor(t, feetMSL(t, 10_000), airspace.Inclusive),
			newCeiling(t, flightLevel(t, 180), airspace.Inclusive),
		},
		"a floor and ceiling at one altitude that both include": {
			newFloor(t, feetMSL(t, 5000), airspace.Inclusive),
			newCeiling(t, feetMSL(t, 5000), airspace.Inclusive),
		},
		"the surface up to unlimited, neither of them an altitude": {
			airspace.Surface(), airspace.UnlimitedCeiling(),
		},
		"an unlimited ceiling is above any floor": {
			newFloor(t, feetMSL(t, 5000), airspace.Inclusive), airspace.UnlimitedCeiling(),
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewVerticalLimits(tc.floor, tc.ceiling)

			require.NoError(t, err)
		})
	}
}

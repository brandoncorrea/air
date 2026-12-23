package airspace_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestAnAirspaceKeepsItsDefinitionAndProvenance(t *testing.T) {
	definition := stadiumTFR(t)
	definition.Distinguisher = "Area B"
	provenance := loadedToday()

	tfr := newAirspace(t, definition, provenance)

	verticalLimits, hasVerticalLimits := tfr.VerticalLimits()
	require.Equal(t, definition.Distinguisher, tfr.Distinguisher())
	require.Equal(t, definition.Kind, tfr.Kind())
	require.Equal(t, definition.LateralBoundary, tfr.LateralBoundary())
	require.True(t, hasVerticalLimits)
	require.Equal(t, definition.VerticalLimits, verticalLimits)
	require.Equal(t, definition.EffectiveWindow, tfr.EffectiveWindow())
	require.Equal(t, definition.Schedule, tfr.Schedule())
	require.Equal(t, provenance, tfr.Provenance())
}

func TestProvenanceHoldsItsInstantsInUTC(t *testing.T) {
	provenance := loadedToday()
	central := time.FixedZone("CST", -6*60*60)
	local := provenance
	local.EffectiveDate = provenance.EffectiveDate.In(central)
	local.LoadedAt = provenance.LoadedAt.In(central)

	require.Equal(t, provenance, newAirspace(t, stadiumTFR(t), local).Provenance())
}

func TestAnAirspaceKeepsItsKind(t *testing.T) {
	for name, kind := range map[string]airspace.Kind{
		"class airspace":       airspace.ClassAirspace,
		"special use airspace": airspace.SpecialUseAirspace,
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			definition.Kind = kind

			require.Equal(t, kind, newAirspace(t, definition, loadedToday()).Kind())
		})
	}
}

func TestAnAuthorizationAltitudeIsNotAVerticalLimit(t *testing.T) {
	cell := newAirspace(t, facilityMapCell(t), loadedToday())

	authorizationAltitude, hasAuthorizationAltitude := cell.AuthorizationAltitude()
	_, hasVerticalLimits := cell.VerticalLimits()
	require.True(t, hasAuthorizationAltitude)
	require.Equal(t, feetAGL(t, 200), authorizationAltitude)
	require.False(t, hasVerticalLimits)
}

func TestARestrictionHasNoAuthorizationAltitude(t *testing.T) {
	_, hasAuthorizationAltitude := newAirspace(t, stadiumTFR(t), loadedToday()).AuthorizationAltitude()

	require.False(t, hasAuthorizationAltitude)
}

func TestAFacilityMapCellCanHaveNoAltitudePreApproved(t *testing.T) {
	definition := facilityMapCell(t)
	definition.AuthorizationAltitude = feetAGL(t, 0)

	authorizationAltitude, hasAuthorizationAltitude := newAirspace(
		t, definition, loadedToday()).AuthorizationAltitude()

	require.True(t, hasAuthorizationAltitude)
	require.Equal(t, feetAGL(t, 0), authorizationAltitude)
}

func TestMixingVerticalLimitsWithAnAuthorizationAltitudeIsRejected(t *testing.T) {
	restriction, cell := stadiumTFR(t), facilityMapCell(t)

	for name, tc := range map[string]struct {
		kind                  airspace.Kind
		verticalLimits        airspace.VerticalLimits
		authorizationAltitude airspace.Altitude
		message               string
	}{
		"a facility map cell with vertical limits too": {
			airspace.UASFacilityMapCell, restriction.VerticalLimits, cell.AuthorizationAltitude,
			"UAS facility map cell has vertical limits, which only other kinds of airspace have",
		},
		"a facility map cell with neither": {
			airspace.UASFacilityMapCell, airspace.VerticalLimits{}, airspace.Altitude{},
			"UAS facility map cell has no authorization altitude",
		},
		"a restriction with an authorization altitude too": {
			airspace.TFR, restriction.VerticalLimits, cell.AuthorizationAltitude,
			"airspace has an authorization altitude, but isn't a UAS facility map cell",
		},
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			definition.Kind = tc.kind
			definition.VerticalLimits = tc.verticalLimits
			definition.AuthorizationAltitude = tc.authorizationAltitude

			_, err := airspace.New(definition, loadedToday())

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestAnAirspaceMissingWhatEveryAirspaceHasIsRejected(t *testing.T) {
	blank := airspace.Provenance{Source: " ", SourceIdentifier: " "}

	_, err := airspace.New(airspace.Definition{}, blank)

	require.EqualError(t, err, "airspace has no kind\n"+
		"airspace has no lateral boundary\n"+
		"airspace has no vertical limits\n"+
		"airspace has no effective window\n"+
		"provenance has no source\n"+
		"provenance has no source identifier\n"+
		"provenance has no effective date\n"+
		"provenance has no load time")
}

// A client keeps an ID across our releases, so this one never changes. The fixtures' times
// differ on every run.
func TestAnAirspacesIDStaysTheSameOnEveryLoad(t *testing.T) {
	areaB := stadiumTFR(t)
	areaB.Distinguisher = "Area B"

	require.Equal(t,
		airspace.ID("522e282d95be4736cb96a8dd1d78a22d7df5af10e2d6c9e0317133c14dc1a0b0"),
		newAirspace(t, areaB, loadedToday()).ID())
}

func TestRecordsThatDifferHaveDifferentIDs(t *testing.T) {
	type key struct {
		source        airspace.Source
		identifier    string
		distinguisher string
	}

	for name, tc := range map[string]struct{ one, other key }{
		"one identifier from two sources": {
			key{source: "faa-tfr", identifier: "6/4823"},
			key{source: "faa-stadiums", identifier: "6/4823"},
		},
		"two areas of one TFR": {
			key{source: "faa-tfr", identifier: "6/4823", distinguisher: "Area A"},
			key{source: "faa-tfr", identifier: "6/4823", distinguisher: "Area B"},
		},
		"an identifier that ends as another's distinguisher starts": {
			key{source: "faa-tfr", identifier: "6/48", distinguisher: "23"},
			key{source: "faa-tfr", identifier: "6/4823"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			idOf := func(k key) airspace.ID {
				definition := stadiumTFR(t)
				definition.Distinguisher = k.distinguisher
				provenance := loadedToday()
				provenance.Source = k.source
				provenance.SourceIdentifier = k.identifier
				return newAirspace(t, definition, provenance).ID()
			}

			require.NotEqual(t, idOf(tc.one), idOf(tc.other))
		})
	}
}

func TestAnAirspaceNeverInEffectIsRejected(t *testing.T) {
	today := startOfToday()
	definition := stadiumTFR(t)
	definition.EffectiveWindow = newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 17, 0)))
	definition.Schedule = newSchedule(t, airspace.NotInEffect,
		newWindow(t, clock(today, 8, 0), airspace.EndsAt(clock(today, 9, 0))),
		newWindow(t, clock(today, 17, 0), airspace.EndsAt(clock(today, 18, 0))))

	_, err := airspace.New(definition, loadedToday())

	require.EqualError(t, err, neverInEffect)
}

func TestAnAirspaceEverInEffectIsAccepted(t *testing.T) {
	today := startOfToday()
	from9To17 := newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 17, 0)))
	from8To9 := newWindow(t, clock(today, 8, 0), airspace.EndsAt(clock(today, 9, 0)))

	for name, schedule := range map[string]airspace.Schedule{
		"a window that ends just after the effective window starts": newSchedule(t, airspace.NotInEffect,
			newWindow(t, clock(today, 8, 0), airspace.EndsAt(clock(today, 9, 1)))),
		"a window that starts just before the effective window ends": newSchedule(t, airspace.NotInEffect,
			newWindow(t, clock(today, 16, 59), airspace.EndsAt(clock(today, 18, 0)))),
		"one window outside the effective window and one inside": newSchedule(t, airspace.NotInEffect,
			from8To9, newWindow(t, clock(today, 12, 0), airspace.EndsAt(clock(today, 13, 0)))),
		"a window outside the effective window, and other times left to a NOTAM": newSchedule(t,
			airspace.PossiblyInEffect, from8To9),
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			definition.EffectiveWindow = from9To17
			definition.Schedule = schedule

			_, err := airspace.New(definition, loadedToday())

			require.NoError(t, err)
		})
	}
}

func TestAnAirspaceWhoseRecurringHoursNeverComeRoundIsRejected(t *testing.T) {
	newYork := loadZone(t, "America/New_York")
	saturday := time.Date(2026, time.January, 17, 0, 0, 0, 0, newYork)
	monday := saturday.AddDate(0, 0, 2)

	for name, effectiveWindow := range map[string]airspace.Window{
		"on days they leave out":         newWindow(t, saturday, airspace.EndsAt(monday)),
		"at times of day they leave out": newWindow(t, clock(monday, 22, 0), airspace.EndsAt(clock(monday, 23, 0))),
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			definition.EffectiveWindow = effectiveWindow
			definition.Schedule = newSchedule(t, airspace.NotInEffect,
				newRecurringHours(t, newYork, hours(t, "08:00", "22:00"), mondayToFriday()...))

			_, err := airspace.New(definition, loadedToday())

			require.EqualError(t, err, neverInEffect)
		})
	}
}

func TestAnAirspaceWhoseRecurringHoursComeRoundOnceIsAccepted(t *testing.T) {
	newYork := loadZone(t, "America/New_York")
	monday := time.Date(2026, time.January, 19, 0, 0, 0, 0, newYork)

	for name, tc := range map[string]struct {
		mondayHours     airspace.Hours
		effectiveWindow airspace.Window
	}{
		"only the end of the night before's": {
			hours(t, "22:00", "06:00"),
			newWindow(t, clock(monday, 24, 0), airspace.EndsAt(clock(monday, 24+6, 0))),
		},
		"only next week's, on the day the effective window started": {
			hours(t, "08:00", "10:00"),
			newWindow(t, clock(monday, 10, 0), airspace.EndsAt(clock(monday, 7*24+9, 0))),
		},
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			definition.EffectiveWindow = tc.effectiveWindow
			definition.Schedule = newSchedule(t, airspace.NotInEffect,
				newRecurringHours(t, newYork, tc.mondayHours, time.Monday))

			_, err := airspace.New(definition, loadedToday())

			require.NoError(t, err)
		})
	}
}

const neverInEffect = "airspace is never in effect: its schedule's windows and recurring hours " +
	"all fall outside its effective window, and it is not in effect at other times"

func newAirspace(
	t *testing.T, definition airspace.Definition, provenance airspace.Provenance,
) airspace.Airspace {
	t.Helper()
	built, err := airspace.New(definition, provenance)
	require.NoError(t, err)
	return built
}

// stadiumTFR takes effect in an hour, for four hours.
func stadiumTFR(t *testing.T) airspace.Definition {
	t.Helper()
	start := time.Now().Add(time.Hour)

	return airspace.Definition{
		Kind:            airspace.TFR,
		LateralBoundary: islandBoundary(t),
		VerticalLimits: newVerticalLimits(t,
			airspace.Surface(), newCeiling(t, feetAGL(t, 3000), airspace.Inclusive)),
		EffectiveWindow: newWindow(t, start, airspace.EndsAt(start.Add(4*time.Hour))),
		Schedule:        continuous(t),
	}
}

func facilityMapCell(t *testing.T) airspace.Definition {
	t.Helper()

	return airspace.Definition{
		Kind:                  airspace.UASFacilityMapCell,
		LateralBoundary:       islandBoundary(t),
		AuthorizationAltitude: feetAGL(t, 200),
		EffectiveWindow: newWindow(t,
			time.Now().AddDate(0, -1, 0), airspace.UntilFurtherNotice()),
		Schedule: continuous(t),
	}
}

func loadedToday() airspace.Provenance {
	now := time.Now().UTC()

	return airspace.Provenance{
		Source:           "faa-tfr",
		SourceIdentifier: "6/4823",
		EffectiveDate:    now.AddDate(0, 0, -1),
		LoadedAt:         now,
	}
}

func islandBoundary(t *testing.T) airspace.LateralBoundary {
	t.Helper()
	boundary, err := airspace.NewLateralBoundary(
		[]airspace.Polygon{islandToItsEast(t)}, defaultLimits())
	require.NoError(t, err)
	return boundary
}

func newVerticalLimits(
	t *testing.T, floor airspace.Floor, ceiling airspace.Ceiling,
) airspace.VerticalLimits {
	t.Helper()
	limits, err := airspace.NewVerticalLimits(floor, ceiling)
	require.NoError(t, err)
	return limits
}

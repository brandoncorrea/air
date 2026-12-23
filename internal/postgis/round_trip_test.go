package postgis_test

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/airspace/airspacetest"
	"bwawan.com/air/internal/postgis/postgistest"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestAnAirspaceIsReadExactlyAsItWasSwappedIn(t *testing.T) {
	t.Parallel()
	database := newPool(t, postgistest.NewDatabase(t))

	for name, change := range map[string]func(*airspace.Definition){
		"with coordinates that no decimal of six places holds": func(d *airspace.Definition) {
			d.LateralBoundary = boundary(t,
				airspace.Polygon{
					airspacetest.Ring(t, -100.0/3, 10.0/3, -30, 10.0/3, -30, 5, -100.0/3, 10.0/3),
				},
				airspace.Polygon{
					airspacetest.Ring(t, 170, 50, 180, 50, 180, 60, 170, 60, 170, 50),
					airspacetest.Ring(t, 172, 52, 172, 58, 178, 58, 178, 52, 172, 52),
				})
		},
		"with a distinguisher in its ID": func(d *airspace.Definition) {
			d.Distinguisher = "Area B"
		},
		"from an altitude above the ground to one above the sea": func(d *airspace.Definition) {
			d.VerticalLimits = verticalLimits(t,
				newFloor(t, feetAGL(t, 700), airspace.Exclusive),
				newCeiling(t, feetMSL(t, 17_999), airspace.Inclusive))
		},
		"from an altitude below the sea to a flight level": func(d *airspace.Definition) {
			d.VerticalLimits = verticalLimits(t,
				newFloor(t, feetMSL(t, -200), airspace.Inclusive),
				newCeiling(t, flightLevel(t, 600), airspace.Exclusive))
		},
		"with an unspecified ceiling": func(d *airspace.Definition) {
			ceiling, err := airspace.UnspecifiedCeiling("the source gives \"TI\"")
			require.NoError(t, err)
			d.VerticalLimits = verticalLimits(t, airspace.Surface(), ceiling)
		},
		"until further notice": func(d *airspace.Definition) {
			d.EffectiveWindow = window(t, time.Now(), airspace.UntilFurtherNotice())
		},
		"continuously in effect": func(d *airspace.Definition) {
			d.Schedule = schedule(t, airspace.InEffect)
		},
		"in effect in windows alone": func(d *airspace.Definition) {
			start := d.EffectiveWindow.Start()
			d.Schedule = schedule(t, airspace.NotInEffect,
				window(t, start, airspace.EndsAt(start.Add(time.Hour))),
				window(t, start.Add(2*time.Hour), airspace.UntilFurtherNotice()))
		},
		"with recurring hours, and other times left to a NOTAM": func(d *airspace.Definition) {
			d.Schedule = schedule(t, airspace.PossiblyInEffect,
				recurringHours(t, "America/Denver", clock(t, 7, 15), clock(t, 24, 0),
					time.Sunday, time.Friday),
				recurringHours(t, "Asia/Kathmandu", clock(t, 22, 30), clock(t, 6, 0), time.Saturday))
		},
		"of class airspace": func(d *airspace.Definition) { d.Kind = airspace.ClassAirspace },
		"of special use airspace": func(d *airspace.Definition) {
			d.Kind = airspace.SpecialUseAirspace
		},
		"of a national security UAS restriction": func(d *airspace.Definition) {
			d.Kind = airspace.NationalSecurityUASRestriction
		},
		"of a UAS facility map cell where no altitude is pre-approved": func(d *airspace.Definition) {
			d.Kind = airspace.UASFacilityMapCell
			d.VerticalLimits = airspace.VerticalLimits{}
			d.AuthorizationAltitude = feetAGL(t, 0)
		},
	} {
		t.Run(name, func(t *testing.T) {
			definition := stadiumTFR(t)
			change(&definition)
			swappedIn, err := airspace.New(definition, loadedNow())
			require.NoError(t, err)
			store := newStore(t, database, snapshottest.TFRs(t))
			require.NoError(t, store.Swap(t.Context(), "faa-tfr", snapshot.New(
				airspace.NewLoad(time.Now()), []airspace.Airspace{swappedIn})))

			last, err := store.Read(t.Context(), "faa-tfr")

			require.NoError(t, err)
			require.Equal(t, []airspace.Airspace{swappedIn}, slices.Collect(last.Airspaces()))
		})
	}
}

// stadiumTFR takes effect in an hour, for four hours.
func stadiumTFR(t *testing.T) airspace.Definition {
	t.Helper()
	start := time.Now().Add(time.Hour)

	return airspace.Definition{
		Kind: airspace.TFR,
		LateralBoundary: boundary(t, airspace.Polygon{
			airspacetest.Ring(t, -78, 37, -76, 37, -77, 39, -78, 37),
		}),
		VerticalLimits:  verticalLimits(t, airspace.Surface(), airspace.UnlimitedCeiling()),
		EffectiveWindow: window(t, start, airspace.EndsAt(start.Add(4*time.Hour))),
	}
}

func loadedNow() airspace.Provenance {
	now := time.Now()
	return airspace.Provenance{
		Source:           "faa-tfr",
		SourceIdentifier: "6/4823",
		EffectiveDate:    now.AddDate(0, 0, -1),
		LoadedAt:         now,
	}
}

func boundary(t *testing.T, polygons ...airspace.Polygon) airspace.LateralBoundary {
	t.Helper()
	b, err := airspace.NewLateralBoundary(polygons, airspace.BoundarySizeLimits{})
	require.NoError(t, err)
	return b
}

func window(t *testing.T, start time.Time, end airspace.End) airspace.Window {
	t.Helper()
	w, err := airspace.NewWindow(start, end)
	require.NoError(t, err)
	return w
}

func schedule(
	t *testing.T, otherTimes airspace.EffectState, periods ...airspace.Period,
) airspace.Schedule {
	t.Helper()
	s, err := airspace.NewSchedule(otherTimes, periods...)
	require.NoError(t, err)
	return s
}

func recurringHours(
	t *testing.T, zoneName string, start, end airspace.TimeOfDay, days ...time.Weekday,
) airspace.RecurringHours {
	t.Helper()
	hours, err := airspace.NewRecurringHours(
		zoneName, airspace.Hours{Start: start, End: end}, days...)
	require.NoError(t, err)
	return hours
}

func clock(t *testing.T, hour, minute int) airspace.TimeOfDay {
	t.Helper()
	timeOfDay, err := airspace.NewTimeOfDay(hour, minute)
	require.NoError(t, err)
	return timeOfDay
}

func verticalLimits(
	t *testing.T, floor airspace.Floor, ceiling airspace.Ceiling,
) airspace.VerticalLimits {
	t.Helper()
	limits, err := airspace.NewVerticalLimits(floor, ceiling)
	require.NoError(t, err)
	return limits
}

func newFloor(
	t *testing.T, altitude airspace.Altitude, inclusivity airspace.Inclusivity,
) airspace.Floor {
	t.Helper()
	floor, err := airspace.NewFloor(altitude, inclusivity)
	require.NoError(t, err)
	return floor
}

func newCeiling(
	t *testing.T, altitude airspace.Altitude, inclusivity airspace.Inclusivity,
) airspace.Ceiling {
	t.Helper()
	ceiling, err := airspace.NewCeiling(altitude, inclusivity)
	require.NoError(t, err)
	return ceiling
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

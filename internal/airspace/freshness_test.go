package airspace_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestDataIsStaleFromTheInstantItReachesItsMaximumAge(t *testing.T) {
	loadedAt := time.Now()
	load := airspace.NewLoad(loadedAt)
	anHour := airspace.NewMaximumAge(time.Hour)

	require.Equal(t, airspace.Fresh,
		load.FreshnessAt(loadedAt.Add(time.Hour-time.Nanosecond), anHour))
	require.Equal(t, airspace.Stale, load.FreshnessAt(loadedAt.Add(time.Hour), anHour))
}

func TestASourceNobodyLoadedIsNeverLoadedRatherThanStale(t *testing.T) {
	var load airspace.Load

	require.Equal(t, airspace.NeverLoaded, load.FreshnessAt(time.Now(), airspace.NewMaximumAge(time.Hour)))
}

func TestAgeRunsFromWhenTheSourceLastConfirmedItsData(t *testing.T) {
	loadedAt := time.Now()
	confirmedAt := loadedAt.Add(50 * time.Minute)
	load := airspace.NewLoad(loadedAt).ConfirmedAt(confirmedAt)
	anHour := airspace.NewMaximumAge(time.Hour)

	require.Equal(t, airspace.Fresh,
		load.FreshnessAt(confirmedAt.Add(time.Hour-time.Nanosecond), anHour))
	require.Equal(t, airspace.Stale, load.FreshnessAt(confirmedAt.Add(time.Hour), anHour))
}

func TestConfirmingASourceThatNeverLoadedDoesNotLoadIt(t *testing.T) {
	now := time.Now()
	load := airspace.Load{}.ConfirmedAt(now)

	require.Equal(t, airspace.NeverLoaded, load.FreshnessAt(now, airspace.NewMaximumAge(time.Hour)))
}

func TestAnEditionIsStaleOnceItsCycleEndsHoweverLatelyItWasConfirmed(t *testing.T) {
	edition := time.Now()
	cycleEnd := edition.Add(28 * day)
	load := newEditionLoad(t, edition).ConfirmedAt(cycleEnd.Add(-time.Minute))

	require.Equal(t, airspace.Fresh,
		load.FreshnessAt(cycleEnd.Add(-time.Nanosecond), threeDaysIn28DayCycles()))
	require.Equal(t, airspace.Stale, load.FreshnessAt(cycleEnd, threeDaysIn28DayCycles()))
}

func TestAnEditionNobodyConfirmsIsStaleBeforeItsCycleEnds(t *testing.T) {
	edition := time.Now()
	load := newEditionLoad(t, edition)

	require.Equal(t, airspace.Stale,
		load.FreshnessAt(edition.Add(3*day), threeDaysIn28DayCycles()))
}

func TestACycleSourceLoadedWithoutItsEditionIsStale(t *testing.T) {
	now := time.Now()

	require.Equal(t, airspace.Stale,
		airspace.NewLoad(now).FreshnessAt(now, threeDaysIn28DayCycles()))
}

func TestRejectsAMaximumAgeThatWouldMakeEveryLoadStale(t *testing.T) {
	for name, tc := range map[string]struct {
		maximumAge airspace.MaximumAge
		message    string
	}{
		"one nobody set": {
			airspace.MaximumAge{}, "maximum age is 0s since the last check, not above zero",
		},
		"one below zero, of a source whose cycle is zero": {
			airspace.NewCycleMaximumAge(-time.Hour, 0),
			"maximum age is -1h0m0s since the last check, not above zero\n" +
				"edition's cycle is 0s, not above zero",
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.EqualError(t, tc.maximumAge.Validate(), tc.message)
		})
	}
}

func TestAcceptsAMaximumAgeAboveZero(t *testing.T) {
	require.NoError(t, airspace.NewMaximumAge(time.Nanosecond).Validate())
	require.NoError(t, airspace.NewCycleMaximumAge(time.Nanosecond, time.Nanosecond).Validate())
}

const day = 24 * time.Hour

func threeDaysIn28DayCycles() airspace.MaximumAge {
	return airspace.NewCycleMaximumAge(3*day, 28*day)
}

func TestALoadKeepsWallClockTimesAlone(t *testing.T) {
	now := time.Now()
	wallClockNow := now.Round(0)

	require.Equal(t, airspace.NewLoad(wallClockNow), airspace.NewLoad(now))
	require.Equal(t, newEditionLoad(t, wallClockNow), newEditionLoad(t, now))
	require.Equal(t, airspace.NewLoad(wallClockNow).ConfirmedAt(wallClockNow),
		airspace.NewLoad(wallClockNow).ConfirmedAt(now))
}

func TestALoadSaysItsEditionAndWhenItsSourceWasLastChecked(t *testing.T) {
	edition := time.Now().UTC().Add(-day)
	lastCheck := edition.Add(time.Hour)
	load, err := airspace.NewEditionLoad(edition, lastCheck)
	require.NoError(t, err)

	loadedEdition, hasEdition := load.Edition()

	require.True(t, hasEdition)
	require.Equal(t, edition, loadedEdition)
	require.Equal(t, lastCheck, load.LastCheck())
}

func TestALoadFromASourceThatPublishesNoEditionsHasNone(t *testing.T) {
	_, hasEdition := airspace.NewLoad(time.Now()).Edition()

	require.False(t, hasEdition)
}

func TestRejectsALoadWithoutAnEditionThatHasTakenEffect(t *testing.T) {
	newYork := time.FixedZone("EST", -5*60*60)
	loadedAt := time.Date(2026, time.December, 23, 7, 0, 0, 0, newYork)

	for name, tc := range map[string]struct {
		edition time.Time
		message string
	}{
		"an edition that takes effect after the load is rejected": {
			loadedAt.Add(time.Second),
			"edition takes effect at 2026-12-23T12:00:01Z, after its load at 2026-12-23T12:00:00Z",
		},
		"an edition without a date is rejected": {
			time.Time{}, "edition has no date it takes effect",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewEditionLoad(tc.edition, loadedAt)

			require.EqualError(t, err, tc.message)
		})
	}
}

func TestALoadIsAheadOfAnyInstantBeforeIt(t *testing.T) {
	loadedAt := time.Now()
	load := airspace.NewLoad(loadedAt)

	require.True(t, load.IsAheadOf(loadedAt.Add(-time.Nanosecond)))
	require.False(t, load.IsAheadOf(loadedAt))
}

// newEditionLoad loads an edition the moment it takes effect.
func newEditionLoad(t *testing.T, edition time.Time) airspace.Load {
	t.Helper()
	load, err := airspace.NewEditionLoad(edition, edition)
	require.NoError(t, err)
	return load
}

package airspace_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestAWindowIncludesItsStartAndExcludesItsEnd(t *testing.T) {
	start := time.Now()
	end := start.Add(time.Hour)
	window := newWindow(t, start, airspace.EndsAt(end))

	for name, tc := range map[string]struct {
		instant time.Time
		want    airspace.EffectState
	}{
		"just before the start": {start.Add(-time.Nanosecond), airspace.NotInEffect},
		"at the start":          {start, airspace.InEffect},
		"just before the end":   {end.Add(-time.Nanosecond), airspace.InEffect},
		"at the end":            {end, airspace.NotInEffect},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, airspace.EffectStateAt(window, continuous(t), tc.instant))
		})
	}
}

func TestAWindowUntilFurtherNoticeNeverEnds(t *testing.T) {
	start := time.Now()
	window := newWindow(t, start, airspace.UntilFurtherNotice())

	require.Equal(t, airspace.InEffect, airspace.EffectStateAt(window, continuous(t), start.AddDate(10_000, 0, 0)))
}

func TestTimesLeftToANOTAMArePossiblyInEffect(t *testing.T) {
	today := startOfToday()
	published := newWindow(t, today.AddDate(0, 0, -7), airspace.UntilFurtherNotice())
	// 0715 - 2330, DAILY; OTHER TIMES BY NOTAM, as it falls today
	schedule := newSchedule(t, airspace.PossiblyInEffect,
		newWindow(t, clock(today, 7, 15), airspace.EndsAt(clock(today, 23, 30))))

	for name, tc := range map[string]struct {
		instant time.Time
		want    airspace.EffectState
	}{
		"before 0715": {clock(today, 7, 14), airspace.PossiblyInEffect},
		"at 0715":     {clock(today, 7, 15), airspace.InEffect},
		"before 2330": {clock(today, 23, 29), airspace.InEffect},
		"at 2330":     {clock(today, 23, 30), airspace.PossiblyInEffect},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, airspace.EffectStateAt(published, schedule, tc.instant))
		})
	}
}

func TestAnAirspaceIsInEffectInEveryWindowOfItsSchedule(t *testing.T) {
	today := startOfToday()
	published := newWindow(t, today, airspace.EndsAt(clock(today, 23, 0)))
	schedule := newSchedule(t, airspace.NotInEffect,
		newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 10, 0))),
		newWindow(t, clock(today, 15, 0), airspace.EndsAt(clock(today, 16, 0))))

	require.Equal(t, airspace.InEffect, airspace.EffectStateAt(published, schedule, clock(today, 9, 30)))
	require.Equal(t, airspace.NotInEffect, airspace.EffectStateAt(published, schedule, clock(today, 12, 0)))
	require.Equal(t, airspace.InEffect, airspace.EffectStateAt(published, schedule, clock(today, 15, 30)))
}

func TestAScheduleNeverReachesPastTheEffectiveWindow(t *testing.T) {
	today := startOfToday()
	published := newWindow(t, today, airspace.EndsAt(clock(today, 12, 0)))
	schedule := newSchedule(t, airspace.PossiblyInEffect,
		newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 15, 0))))

	state := airspace.EffectStateAt(published, schedule, clock(today, 13, 0))

	require.Equal(t, airspace.NotInEffect, state)
}

func TestAnAirspaceWhoseTimesWereNeverSetIsPossiblyInEffect(t *testing.T) {
	state := airspace.EffectStateAt(airspace.Window{}, airspace.Schedule{}, time.Now())

	require.Equal(t, airspace.PossiblyInEffect, state)
}

func TestAScheduleThatIsNeverInEffectIsRejected(t *testing.T) {
	_, err := airspace.NewSchedule(airspace.NotInEffect)

	require.EqualError(t, err,
		"schedule is never in effect: "+
			"it has no windows or recurring hours, and is not in effect at other times")
}

func TestAScheduleKeepsItsPeriodsWhenTheCallersSliceChanges(t *testing.T) {
	today := startOfToday()
	morning := newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 10, 0)))
	afternoon := newWindow(t, clock(today, 15, 0), airspace.EndsAt(clock(today, 16, 0)))
	periods := []airspace.Period{morning}
	schedule := newSchedule(t, airspace.NotInEffect, periods...)

	periods[0] = afternoon

	require.Equal(t, airspace.InEffect, stateAt(schedule, clock(today, 9, 30)))
}

func TestAScheduleSaysItsPeriodsAndItsStateAtOtherTimes(t *testing.T) {
	today := startOfToday()
	morning := newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 10, 0)))
	weekdays := newRecurringHours(t, time.UTC, hours(t, "08:00", "22:00"), mondayToFriday()...)

	schedule := newSchedule(t, airspace.NotInEffect, morning, weekdays)

	require.Equal(t, []airspace.Period{morning, weekdays}, schedule.Periods())
	require.Equal(t, airspace.NotInEffect, schedule.OtherTimes())
}

func TestAScheduleKeepsItsPeriodsWhenTheOnesItReturnedChange(t *testing.T) {
	today := startOfToday()
	morning := newWindow(t, clock(today, 9, 0), airspace.EndsAt(clock(today, 10, 0)))
	schedule := newSchedule(t, airspace.NotInEffect, morning)

	schedule.Periods()[0] = newWindow(t, clock(today, 15, 0), airspace.EndsAt(clock(today, 16, 0)))

	require.Equal(t, []airspace.Period{morning}, schedule.Periods())
}

// continuous is the schedule of an airspace in effect throughout its effective window.
func continuous(t *testing.T) airspace.Schedule {
	t.Helper()
	return newSchedule(t, airspace.InEffect)
}

func newSchedule(
	t *testing.T, otherTimes airspace.EffectState, periods ...airspace.Period,
) airspace.Schedule {
	t.Helper()
	schedule, err := airspace.NewSchedule(otherTimes, periods...)
	require.NoError(t, err)
	return schedule
}

func startOfToday() time.Time {
	return time.Now().UTC().Truncate(24 * time.Hour)
}

func clock(day time.Time, hour, minute int) time.Time {
	return day.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
}

func newWindow(t *testing.T, start time.Time, end airspace.End) airspace.Window {
	t.Helper()
	window, err := airspace.NewWindow(start, end)
	require.NoError(t, err)
	return window
}

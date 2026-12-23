package airspace_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestRecurringHoursKeepToTheirZonesClocksAllYear(t *testing.T) {
	losAngeles := loadZone(t, "America/Los_Angeles")
	// 0715 - 2330, DAILY; OTHER TIMES BY NOTAM
	schedule := newSchedule(t, airspace.PossiblyInEffect,
		newRecurringHours(t, losAngeles, hours(t, "07:15", "23:30"), daily()...))

	for name, day := range map[string]time.Time{
		"in standard time":        time.Date(2026, time.January, 14, 0, 0, 0, 0, losAngeles),
		"in daylight saving time": time.Date(2026, time.July, 15, 0, 0, 0, 0, losAngeles),
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, airspace.PossiblyInEffect, stateAt(schedule, clock(day, 7, 14)))
			require.Equal(t, airspace.InEffect, stateAt(schedule, clock(day, 7, 15)))
			require.Equal(t, airspace.InEffect, stateAt(schedule, clock(day, 23, 29)))
			require.Equal(t, airspace.PossiblyInEffect, stateAt(schedule, clock(day, 23, 30)))
		})
	}
}

func TestRecurringHoursKeepToTheirZonesDays(t *testing.T) {
	newYork := loadZone(t, "America/New_York")
	// 0800 - 2200, MON - FRI
	schedule := newSchedule(t, airspace.NotInEffect,
		newRecurringHours(t, newYork, hours(t, "08:00", "22:00"), mondayToFriday()...))
	sunday := time.Date(2026, time.January, 11, 0, 0, 0, 0, newYork)

	// In UTC, 21:30 in New York is already the next day.
	require.Equal(t, airspace.NotInEffect, stateAt(schedule, clock(sunday, 21, 30)))
	require.Equal(t, airspace.InEffect, stateAt(schedule, clock(sunday.AddDate(0, 0, 1), 21, 30)))
	require.Equal(t, airspace.InEffect, stateAt(schedule, clock(sunday.AddDate(0, 0, 5), 21, 30)))
	require.Equal(t, airspace.NotInEffect, stateAt(schedule, clock(sunday.AddDate(0, 0, 6), 21, 30)))
}

func TestRecurringHoursEndTheNextDayWhenTheirEndIsNotAfterTheirStart(t *testing.T) {
	chicago := loadZone(t, "America/Chicago")
	friday := time.Date(2026, time.January, 16, 0, 0, 0, 0, chicago)
	saturday := friday.AddDate(0, 0, 1)

	for name, tc := range map[string]struct {
		hours airspace.Hours
		start time.Time
		end   time.Time
	}{
		"0600 - 0200": {hours(t, "06:00", "02:00"), clock(friday, 6, 0), clock(saturday, 2, 0)},
		"0700 - 0000": {hours(t, "07:00", "00:00"), clock(friday, 7, 0), saturday},
		"0700 - 2400": {hours(t, "07:00", "24:00"), clock(friday, 7, 0), saturday},
		"0600 - 0600": {hours(t, "06:00", "06:00"), clock(friday, 6, 0), clock(saturday, 6, 0)},
	} {
		t.Run(name, func(t *testing.T) {
			schedule := newSchedule(t, airspace.NotInEffect,
				newRecurringHours(t, chicago, tc.hours, time.Friday))

			require.Equal(t, airspace.NotInEffect, stateAt(schedule, tc.start.Add(-time.Minute)))
			require.Equal(t, airspace.InEffect, stateAt(schedule, tc.start))
			require.Equal(t, airspace.InEffect, stateAt(schedule, tc.end.Add(-time.Minute)))
			require.Equal(t, airspace.NotInEffect, stateAt(schedule, tc.end))
		})
	}
}

// The clocks in New York change at 02:00, 07:00 UTC on 8 March 2026 and 06:00 UTC on
// 1 November.
func TestRecurringHoursStartAtTheEarlierAndEndAtTheLaterReadingOfAClockThatChanges(t *testing.T) {
	newYork := loadZone(t, "America/New_York")
	march := time.Date(2026, time.March, 8, 0, 0, 0, 0, time.UTC)
	november := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)

	for name, tc := range map[string]struct {
		hours airspace.Hours
		start time.Time
		end   time.Time
	}{
		"0215 - 0245, which the clocks skip": {
			hours: hours(t, "02:15", "02:45"),
			start: clock(march, 6, 15),
			end:   clock(march, 7, 45),
		},
		"0300 - 0400, from the change itself": {
			hours: hours(t, "03:00", "04:00"),
			start: clock(march, 7, 0),
			end:   clock(march, 8, 0),
		},
		"0130 - 0300, whose start comes twice": {
			hours: hours(t, "01:30", "03:00"),
			start: clock(november, 5, 30),
			end:   clock(november, 8, 0),
		},
		"2200 - 0130, whose end comes twice": {
			hours: hours(t, "22:00", "01:30"),
			start: clock(november, 2, 0),
			end:   clock(november, 6, 30),
		},
		"0200 - 0300, after the hour that comes twice": {
			hours: hours(t, "02:00", "03:00"),
			start: clock(november, 7, 0),
			end:   clock(november, 8, 0),
		},
	} {
		t.Run(name, func(t *testing.T) {
			schedule := newSchedule(t, airspace.NotInEffect,
				newRecurringHours(t, newYork, tc.hours, daily()...))

			require.Equal(t, airspace.NotInEffect, stateAt(schedule, tc.start.Add(-time.Minute)))
			require.Equal(t, airspace.InEffect, stateAt(schedule, tc.start))
			require.Equal(t, airspace.InEffect, stateAt(schedule, tc.end.Add(-time.Minute)))
			require.Equal(t, airspace.NotInEffect, stateAt(schedule, tc.end))
		})
	}
}

func TestRecurringHoursThatStartAtASkippedMidnightReachBackToTheDayBefore(t *testing.T) {
	// Havana's clocks go from 00:00 to 01:00 on Sunday 8 March 2026, at 05:00 UTC.
	havana := loadZone(t, "America/Havana")
	schedule := newSchedule(t, airspace.NotInEffect,
		newRecurringHours(t, havana, hours(t, "00:00", "04:00"), time.Sunday))
	start := time.Date(2026, time.March, 8, 4, 0, 0, 0, time.UTC)

	require.Equal(t, airspace.NotInEffect, stateAt(schedule, start.Add(-time.Minute)))
	require.Equal(t, airspace.InEffect, stateAt(schedule, start))
}

func TestRecurringHoursWhoseZoneWillNotLoadAreRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		zoneName string
		want     string
	}{
		"a zone the time zone database doesn't hold": {
			zoneName: "America/Atlantis",
			want: `time zone "America/Atlantis" won't load: ` +
				"unknown time zone America/Atlantis",
		},
		"no zone, which Go loads as UTC": {
			zoneName: "",
			want:     `time zone "" isn't an IANA time zone`,
		},
		"Local, which Go loads as this machine's zone": {
			zoneName: "Local",
			want:     `time zone "Local" isn't an IANA time zone`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewRecurringHours(tc.zoneName, hours(t, "07:15", "23:30"), daily()...)

			require.EqualError(t, err, tc.want)
		})
	}
}

func TestRecurringHoursThatCouldNeverStartAreRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		days []time.Weekday
		want string
	}{
		"no days": {
			days: nil,
			want: "recurring hours have no days",
		},
		"a day before Sunday": {
			days: []time.Weekday{time.Monday, time.Sunday - 1},
			want: "recurring hours have day -1, not one from 0 (Sunday) to 6 (Saturday)",
		},
		"a day after Saturday": {
			days: []time.Weekday{time.Monday, time.Saturday + 1},
			want: "recurring hours have day 7, not one from 0 (Sunday) to 6 (Saturday)",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewRecurringHours("America/Denver", hours(t, "07:15", "23:30"), tc.days...)

			require.EqualError(t, err, tc.want)
		})
	}
}

func TestRecurringHoursThatStartAtTheEndOfADayAreRejected(t *testing.T) {
	_, err := airspace.NewRecurringHours("America/Denver", hours(t, "24:00", "00:00"), daily()...)

	require.EqualError(t, err,
		"recurring hours start at 24:00, which ends a day: start them at 00:00 on the next")
}

func TestRecurringHoursKeepTheirDaysWhenTheCallersSliceChanges(t *testing.T) {
	denver := loadZone(t, "America/Denver")
	friday := time.Date(2026, time.January, 16, 0, 0, 0, 0, denver)
	days := []time.Weekday{time.Friday}
	schedule := newSchedule(t, airspace.NotInEffect,
		newRecurringHours(t, denver, hours(t, "08:00", "22:00"), days...))

	days[0] = time.Monday

	require.Equal(t, airspace.InEffect, stateAt(schedule, clock(friday, 12, 0)))
}

func TestRecurringHoursSayTheirZoneHoursAndDays(t *testing.T) {
	overnight := hours(t, "22:15", "24:00")

	recurring := newRecurringHours(t, loadZone(t, "America/Denver"), overnight, time.Friday, time.Sunday)

	require.Equal(t, "America/Denver", recurring.ZoneName())
	require.Equal(t, overnight, recurring.Hours())
	require.Equal(t, []time.Weekday{time.Friday, time.Sunday}, recurring.Days())
}

func TestRecurringHoursKeepTheirDaysWhenTheOnesTheyReturnedChange(t *testing.T) {
	recurring := newRecurringHours(t, time.UTC, hours(t, "08:00", "22:00"), time.Friday)

	recurring.Days()[0] = time.Monday

	require.Equal(t, []time.Weekday{time.Friday}, recurring.Days())
}

func TestATimeOfDaySaysWhatAClockShows(t *testing.T) {
	for name, tc := range map[string]struct{ hour, minute int }{
		"a time between two hours":     {22, 15},
		"the midnight that ends a day": {24, 0},
	} {
		t.Run(name, func(t *testing.T) {
			shown, err := airspace.NewTimeOfDay(tc.hour, tc.minute)
			require.NoError(t, err)

			hour, minute := shown.Clock()

			require.Equal(t, tc.hour, hour)
			require.Equal(t, tc.minute, minute)
		})
	}
}

func TestATimeNoClockShowsIsRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		hour, minute int
		want         string
	}{
		"a negative hour":             {-1, 0, "-1:00 is not a time of day from 00:00 to 24:00"},
		"a negative minute":           {7, -1, "07:-1 is not a time of day from 00:00 to 24:00"},
		"a sixtieth minute":           {7, 60, "07:60 is not a time of day from 00:00 to 24:00"},
		"an hour too big to multiply": {2562048, 0, "2562048:00 is not a time of day from 00:00 to 24:00"},
		"past the end of the day":     {24, 1, "24:01 is not a time of day from 00:00 to 24:00"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := airspace.NewTimeOfDay(tc.hour, tc.minute)

			require.EqualError(t, err, tc.want)
		})
	}
}

// stateAt is the state of an airspace with schedule, long since published, at instant.
func stateAt(schedule airspace.Schedule, instant time.Time) airspace.EffectState {
	return airspace.EffectStateAt(airspace.Window{}, schedule, instant)
}

func newRecurringHours(
	t *testing.T, zone *time.Location, hours airspace.Hours, days ...time.Weekday,
) airspace.RecurringHours {
	t.Helper()
	recurring, err := airspace.NewRecurringHours(zone.String(), hours, days...)
	require.NoError(t, err)
	return recurring
}

func daily() []time.Weekday {
	return append(mondayToFriday(), time.Saturday, time.Sunday)
}

func mondayToFriday() []time.Weekday {
	return []time.Weekday{
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday,
	}
}

func hours(t *testing.T, start, end string) airspace.Hours {
	t.Helper()
	return airspace.Hours{Start: timeOfDay(t, start), End: timeOfDay(t, end)}
}

func timeOfDay(t *testing.T, clock string) airspace.TimeOfDay {
	t.Helper()
	var hour, minute int
	_, err := fmt.Sscanf(clock, "%d:%d", &hour, &minute)
	require.NoError(t, err)
	parsed, err := airspace.NewTimeOfDay(hour, minute)
	require.NoError(t, err)
	return parsed
}

func loadZone(t *testing.T, name string) *time.Location {
	t.Helper()
	zone, err := time.LoadLocation(name)
	require.NoError(t, err)
	return zone
}

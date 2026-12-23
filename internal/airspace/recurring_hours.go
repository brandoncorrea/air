package airspace

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"time"
)

// RecurringHours are hours that start on days of the week, by the clocks of an IANA time
// zone.
type RecurringHours struct {
	zone  *time.Location
	hours Hours
	days  []time.Weekday
}

// Hours run from Start until End, which they exclude. An End that is not after Start is on
// the next day.
type Hours struct {
	Start TimeOfDay
	End   TimeOfDay
}

// TimeOfDay is a time a clock shows, or 24:00, the midnight that ends a day.
type TimeOfDay struct {
	sinceMidnight time.Duration
}

const endOfDay = 24 * time.Hour

func NewTimeOfDay(hour, minute int) (TimeOfDay, error) {
	sinceMidnight := time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute

	isShownByAClock := hour >= 0 && hour <= 24 && minute >= 0 && minute < 60 &&
		sinceMidnight <= endOfDay
	if !isShownByAClock {
		return TimeOfDay{}, fmt.Errorf(
			"%02d:%02d is not a time of day from 00:00 to 24:00", hour, minute)
	}
	return TimeOfDay{sinceMidnight: sinceMidnight}, nil
}

func (t TimeOfDay) Clock() (hour, minute int) {
	return int(t.sinceMidnight / time.Hour), int(t.sinceMidnight % time.Hour / time.Minute)
}

func NewRecurringHours(zoneName string, hours Hours, days ...time.Weekday) (RecurringHours, error) {
	zone, err := loadZone(zoneName)
	if err != nil {
		return RecurringHours{}, err
	}
	if hours.Start.sinceMidnight == endOfDay {
		return RecurringHours{}, errors.New(
			"recurring hours start at 24:00, which ends a day: start them at 00:00 on the next")
	}
	if err := requireDaysOfTheWeek(days); err != nil {
		return RecurringHours{}, err
	}
	return RecurringHours{zone: zone, hours: hours, days: slices.Clone(days)}, nil
}

func (r RecurringHours) ZoneName() string { return r.zone.String() }

func (r RecurringHours) Hours() Hours { return r.hours }

func (r RecurringHours) Days() []time.Weekday { return slices.Clone(r.days) }

func loadZone(name string) (*time.Location, error) {
	// LoadLocation answers these with UTC and with this machine's zone.
	if name == "" || name == "Local" {
		return nil, fmt.Errorf("time zone %q isn't an IANA time zone", name)
	}
	zone, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("time zone %q won't load: %w", name, err)
	}
	return zone, nil
}

func requireDaysOfTheWeek(days []time.Weekday) error {
	if len(days) == 0 {
		return errors.New("recurring hours have no days")
	}
	for _, day := range days {
		if day < time.Sunday || day > time.Saturday {
			return fmt.Errorf("recurring hours have day %d, not one from 0 (Sunday) to 6 (Saturday)", day)
		}
	}
	return nil
}

func (r RecurringHours) contains(instant time.Time) bool {
	const throughTomorrow = 3 // its hours can start today, where a clock change skips midnight

	for window := range r.windowsFromDayBefore(instant, throughTomorrow) {
		if window.contains(instant) {
			return true
		}
	}
	return false
}

func (r RecurringHours) overlaps(other Window) bool {
	const throughAWeekLater = 9 // every day of the week has then started since other did

	for window := range r.windowsFromDayBefore(other.start, throughAWeekLater) {
		if window.overlaps(other) {
			return true
		}
	}
	return false
}

// windowsFromDayBefore yields the hours that start on each of a number of days. The first is
// the day before instant, whose hours can run past midnight.
func (r RecurringHours) windowsFromDayBefore(instant time.Time, days int) iter.Seq[Window] {
	return func(yield func(Window) bool) {
		year, month, today := instant.In(r.zone).Date()
		for i := range days {
			date := time.Date(year, month, today-1+i, 0, 0, 0, 0, time.UTC)
			if slices.Contains(r.days, date.Weekday()) && !yield(r.windowStartingOn(date)) {
				return
			}
		}
	}
}

func (r RecurringHours) windowStartingOn(date time.Time) Window {
	start := date.Add(r.hours.Start.sinceMidnight)
	end := date.Add(r.hours.End.sinceMidnight)
	if !end.After(start) {
		end = end.AddDate(0, 0, 1)
	}

	earliestStart, _ := r.instantsShowing(start)
	_, latestEnd := r.instantsShowing(end)
	return Window{start: earliestStart, end: EndsAt(latestEnd)}
}

// instantsShowing returns the earliest and latest instants at which the zone's clocks show
// clockTime, a date and time held as if in UTC. They differ only for a time that a clock
// change skips or repeats, which is read by both the offset before the change and the one
// after.
func (r RecurringHours) instantsShowing(clockTime time.Time) (earliest, latest time.Time) {
	byOffsetBefore := clockTime.Add(-r.offsetAt(clockTime.AddDate(0, 0, -1)))
	byOffsetAfter := clockTime.Add(-r.offsetAt(clockTime.AddDate(0, 0, 1)))

	// Read again by the offset then in force, a time the change left alone has one reading.
	earliest = clockTime.Add(-r.offsetAt(byOffsetBefore))
	latest = clockTime.Add(-r.offsetAt(byOffsetAfter))
	return earliest, latest
}

func (r RecurringHours) offsetAt(instant time.Time) time.Duration {
	_, seconds := instant.In(r.zone).Zone()
	return time.Duration(seconds) * time.Second
}

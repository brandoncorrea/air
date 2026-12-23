package postgis

import (
	"errors"
	"fmt"
	"time"

	"bwawan.com/air/internal/airspace"
)

// schedule keeps its windows apart from its recurring hours. An airspace is in effect in all
// of them alike, so the order between the two is lost and doesn't matter.
type schedule struct {
	Windows        []window             `json:"windows"`
	RecurringHours []recurringHours     `json:"recurring_hours"`
	OtherTimes     airspace.EffectState `json:"other_times"`
}

type window struct {
	Start                time.Time `json:"start"`
	End                  time.Time `json:"end,omitzero"`
	IsUntilFurtherNotice bool      `json:"is_until_further_notice,omitzero"`
}

type recurringHours struct {
	Zone  string         `json:"zone"`
	Start timeOfDay      `json:"start"`
	End   timeOfDay      `json:"end"`
	Days  []time.Weekday `json:"days"` // from 0, Sunday
}

type timeOfDay struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

func scheduleOf(s airspace.Schedule) (schedule, error) {
	encoded := schedule{OtherTimes: s.OtherTimes()}
	for _, period := range s.Periods() {
		switch period := period.(type) {
		case airspace.Window:
			encoded.Windows = append(encoded.Windows, windowOf(period))
		case airspace.RecurringHours:
			encoded.RecurringHours = append(encoded.RecurringHours, recurringHoursOf(period))
		default:
			return schedule{}, fmt.Errorf("can't write a period of type %T", period)
		}
	}
	return encoded, nil
}

func windowOf(w airspace.Window) window {
	end, hasEnd := w.End().Instant()
	return window{Start: w.Start(), End: end, IsUntilFurtherNotice: !hasEnd}
}

func recurringHoursOf(r airspace.RecurringHours) recurringHours {
	return recurringHours{
		Zone:  r.ZoneName(),
		Start: timeOfDayOf(r.Hours().Start),
		End:   timeOfDayOf(r.Hours().End),
		Days:  r.Days(),
	}
}

func timeOfDayOf(t airspace.TimeOfDay) timeOfDay {
	hour, minute := t.Clock()
	return timeOfDay{Hour: hour, Minute: minute}
}

func (s schedule) value() (airspace.Schedule, error) {
	var periods []airspace.Period
	for _, encoded := range s.Windows {
		window, err := encoded.value()
		if err != nil {
			return airspace.Schedule{}, err
		}
		periods = append(periods, window)
	}
	for _, encoded := range s.RecurringHours {
		hours, err := encoded.value()
		if err != nil {
			return airspace.Schedule{}, err
		}
		periods = append(periods, hours)
	}
	return airspace.NewSchedule(s.OtherTimes, periods...)
}

func (w window) value() (airspace.Window, error) {
	if w.IsUntilFurtherNotice {
		return airspace.NewWindow(w.Start, airspace.UntilFurtherNotice())
	}
	return airspace.NewWindow(w.Start, airspace.EndsAt(w.End))
}

func (r recurringHours) value() (airspace.RecurringHours, error) {
	start, startErr := r.Start.value()
	end, endErr := r.End.value()
	if err := errors.Join(startErr, endErr); err != nil {
		return airspace.RecurringHours{}, err
	}
	return airspace.NewRecurringHours(r.Zone, airspace.Hours{Start: start, End: end}, r.Days...)
}

func (t timeOfDay) value() (airspace.TimeOfDay, error) {
	return airspace.NewTimeOfDay(t.Hour, t.Minute)
}

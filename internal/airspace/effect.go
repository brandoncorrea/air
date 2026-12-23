package airspace

import (
	"errors"
	"slices"
	"time"
)

// EffectState is what an airspace's data says about whether it is in effect at an instant.
type EffectState int

const (
	// PossiblyInEffect is the zero value, so times nobody set never read as not in effect.
	PossiblyInEffect EffectState = iota
	InEffect
	NotInEffect
)

// Schedule is when an airspace is in effect within its effective window.
type Schedule struct {
	periods    []Period
	otherTimes EffectState
}

// Period is a Window, or RecurringHours.
type Period interface {
	contains(instant time.Time) bool
	overlaps(window Window) bool
}

// NewSchedule returns the schedule of an airspace in effect in each of periods. otherTimes
// is its state outside them: PossiblyInEffect when the source leaves them to a NOTAM, and
// InEffect, with no periods, for a continuous airspace.
func NewSchedule(otherTimes EffectState, periods ...Period) (Schedule, error) {
	if len(periods) == 0 && otherTimes == NotInEffect {
		return Schedule{}, errors.New("schedule is never in effect: " +
			"it has no windows or recurring hours, and is not in effect at other times")
	}
	return Schedule{periods: slices.Clone(periods), otherTimes: otherTimes}, nil
}

func (s Schedule) Periods() []Period { return slices.Clone(s.periods) }

func (s Schedule) OtherTimes() EffectState { return s.otherTimes }

func EffectStateAt(effectiveWindow Window, schedule Schedule, instant time.Time) EffectState {
	if !effectiveWindow.contains(instant) {
		return NotInEffect
	}
	return schedule.stateAt(instant)
}

func (s Schedule) stateAt(instant time.Time) EffectState {
	for _, period := range s.periods {
		if period.contains(instant) {
			return InEffect
		}
	}
	return s.otherTimes
}

func (s Schedule) isNeverInEffectWithin(effectiveWindow Window) bool {
	if s.otherTimes != NotInEffect {
		return false
	}
	return !slices.ContainsFunc(s.periods, func(period Period) bool {
		return period.overlaps(effectiveWindow)
	})
}

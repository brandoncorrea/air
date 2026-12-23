package airspace

import (
	"errors"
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
	windows    []Window
	otherTimes EffectState
}

// NewSchedule returns the schedule of an airspace in effect in each of windows. otherTimes
// is its state outside them: PossiblyInEffect when the source leaves them to a NOTAM, and
// InEffect, with no windows, for a continuous airspace.
func NewSchedule(otherTimes EffectState, windows ...Window) (Schedule, error) {
	if len(windows) == 0 && otherTimes == NotInEffect {
		return Schedule{}, errors.New(
			"schedule is never in effect: it has no windows, and is not in effect at other times")
	}
	return Schedule{windows: windows, otherTimes: otherTimes}, nil
}

func EffectStateAt(effectiveWindow Window, schedule Schedule, instant time.Time) EffectState {
	if !effectiveWindow.contains(instant) {
		return NotInEffect
	}
	return schedule.stateAt(instant)
}

func (s Schedule) stateAt(instant time.Time) EffectState {
	for _, window := range s.windows {
		if window.contains(instant) {
			return InEffect
		}
	}
	return s.otherTimes
}

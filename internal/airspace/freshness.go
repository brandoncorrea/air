package airspace

import (
	"errors"
	"fmt"
	"time"
)

// Freshness is whether a source's data is recent enough to answer from.
type Freshness int

const (
	// NeverLoaded is the zero value, so a source nobody loaded never reads as fresh.
	NeverLoaded Freshness = iota
	Fresh
	Stale
)

// MaximumAge is how old a source's data can grow before it is stale.
type MaximumAge struct {
	sinceCheck        time.Duration
	publishesEditions bool
	cycle             time.Duration
}

// NewMaximumAge returns the maximum age of a source that publishes no editions. It counts
// from the last successful check.
func NewMaximumAge(sinceCheck time.Duration) MaximumAge {
	return MaximumAge{sinceCheck: sinceCheck}
}

// NewCycleMaximumAge returns the maximum age of a source that publishes an edition each
// cycle, whose data is also stale once its edition's cycle ends.
func NewCycleMaximumAge(sinceCheck, cycle time.Duration) MaximumAge {
	return MaximumAge{sinceCheck: sinceCheck, publishesEditions: true, cycle: cycle}
}

// Validate rejects a maximum age at which every load is stale at once.
func (m MaximumAge) Validate() error {
	var problems []error
	if m.sinceCheck <= 0 {
		problems = append(problems,
			fmt.Errorf("maximum age is %s since the last check, not above zero", m.sinceCheck))
	}
	if m.publishesEditions && m.cycle <= 0 {
		problems = append(problems, fmt.Errorf("edition's cycle is %s, not above zero", m.cycle))
	}
	return errors.Join(problems...)
}

// Load is when air got the data it holds from a source, and last knew it to be current. The
// zero value is a source that never loaded. Its times are in UTC, which also drops the
// monotonic reading: that clock stops while a host is suspended, so data would read as fresh.
type Load struct {
	edition   time.Time
	lastCheck time.Time
}

func NewLoad(instant time.Time) Load {
	return Load{lastCheck: instant.UTC()}
}

// NewEditionLoad returns the load at instant of the edition that took effect at edition.
func NewEditionLoad(edition, instant time.Time) (Load, error) {
	edition, instant = edition.UTC(), instant.UTC()
	if edition.IsZero() {
		return Load{}, errors.New("edition has no date it takes effect")
	}
	if edition.After(instant) {
		return Load{}, fmt.Errorf("edition takes effect at %s, after its load at %s",
			edition.Format(time.RFC3339), instant.Format(time.RFC3339))
	}
	return Load{edition: edition, lastCheck: instant}, nil
}

// Edition returns when the load's edition took effect, or false for a load without one.
func (l Load) Edition() (time.Time, bool) { return l.edition, !l.edition.IsZero() }

func (l Load) LastCheck() time.Time { return l.lastCheck }

// ConfirmedAt returns the load once its source has said, as with a 304, that its data hasn't
// changed since.
func (l Load) ConfirmedAt(instant time.Time) Load {
	if l.isLoaded() {
		l.lastCheck = instant.UTC()
	}
	return l
}

// IsAheadOf reports whether the load is dated after instant. An edition never takes effect
// after its load, so one that isn't ahead of now is in effect.
func (l Load) IsAheadOf(instant time.Time) bool { return l.lastCheck.After(instant) }

func (l Load) FreshnessAt(instant time.Time, maximumAge MaximumAge) Freshness {
	if !l.isLoaded() {
		return NeverLoaded
	}
	if !instant.Before(l.staleFrom(maximumAge)) {
		return Stale
	}
	return Fresh
}

func (l Load) staleFrom(maximumAge MaximumAge) time.Time {
	ageReached := l.lastCheck.Add(maximumAge.sinceCheck)
	cycleEnd := l.edition.Add(maximumAge.cycle)

	if maximumAge.publishesEditions && cycleEnd.Before(ageReached) {
		return cycleEnd
	}
	return ageReached
}

func (l Load) isLoaded() bool { return !l.lastCheck.IsZero() }

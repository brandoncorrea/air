package snapshot

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"bwawan.com/air/internal/airspace"
)

// Registration is what a Store must know of a source before it holds any of its data. Every
// field is required.
type Registration struct {
	Source     airspace.Source
	MaximumAge airspace.MaximumAge
	Coverage   airspace.Coverage

	// The fewest airspaces a load may have, and the most of the last load's it may lose: 0.2 is
	// a fifth of them. Swap checks neither.
	MinimumCount    int
	ShrinkThreshold float64
}

// Registry is the sources registered with a store. Every store asks it what to answer from and
// what to hold, so that no two differ.
type Registry struct {
	registrations map[airspace.Source]Registration // never changes once NewRegistry returns
}

func NewRegistry(registrations ...Registration) (Registry, error) {
	registry := Registry{registrations: map[airspace.Source]Registration{}}

	var problems []error
	for _, registration := range registrations {
		for _, problem := range registry.register(registration) {
			problems = append(problems, fmt.Errorf("register %q: %w", registration.Source, problem))
		}
	}
	if len(problems) > 0 {
		return Registry{}, errors.Join(problems...)
	}
	return registry, nil
}

func (r Registry) register(registration Registration) []error {
	problems := registration.problems()
	if _, isRegistered := r.registrations[registration.Source]; isRegistered {
		problems = append(problems, errors.New("source is already registered"))
	}
	r.registrations[registration.Source] = registration
	return problems
}

// CheckFresh fails with ErrStale or ErrNeverLoaded unless last, the load a store holds from
// source, is fresh now.
func (r Registry) CheckFresh(source airspace.Source, last airspace.Load) error {
	registration, isRegistered := r.registrations[source]
	if !isRegistered {
		return ErrNeverLoaded
	}
	switch last.FreshnessAt(time.Now(), registration.MaximumAge) {
	case airspace.Fresh:
		return nil
	case airspace.Stale:
		return ErrStale
	case airspace.NeverLoaded:
	}
	return ErrNeverLoaded
}

// CheckSwap refuses a source nobody registered, and a load dated in the future, like that of
// an edition that hasn't taken effect.
func (r Registry) CheckSwap(source airspace.Source, next airspace.Load) error {
	if _, isRegistered := r.registrations[source]; !isRegistered {
		return errors.New("source isn't registered")
	}
	if next.IsAheadOf(time.Now()) {
		return errors.New("snapshot's load is dated in the future")
	}
	return nil
}

func (r Registration) problems() []error {
	var problems []error
	if strings.TrimSpace(string(r.Source)) == "" {
		problems = append(problems, errors.New("source has no name"))
	}
	if err := r.MaximumAge.Validate(); err != nil {
		problems = append(problems, err)
	}
	if r.Coverage.IsUnset() {
		problems = append(problems, errors.New("source has no coverage"))
	}
	if r.MinimumCount <= 0 {
		problems = append(problems, fmt.Errorf("minimum count is %d, not above zero", r.MinimumCount))
	}
	if !isShareOfALoad(r.ShrinkThreshold) {
		problems = append(problems,
			fmt.Errorf("shrink threshold is %v, not between 0 and 1", r.ShrinkThreshold))
	}
	return problems
}

func isShareOfALoad(threshold float64) bool { return threshold > 0 && threshold < 1 }

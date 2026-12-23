package snapshot

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"bwawan.com/air/internal/airspace"
)

// ErrNeverLoaded says that air holds no data from a source, whether it is registered or not.
var ErrNeverLoaded = errors.New("source has never loaded")

// ErrStale says that the data air holds from a source is too old to answer from.
var ErrStale = errors.New("source is stale")

// ErrRepeatedID says that two airspaces of a snapshot share an ID.
var ErrRepeatedID = errors.New("two airspaces share an ID")

// Store holds the last snapshot of each source registered with it. Goroutines can share one.
type Store struct {
	sources map[airspace.Source]*heldSource // never changes once NewStore returns
}

type heldSource struct {
	registration Registration
	last         atomic.Pointer[Snapshot]
}

func NewStore(registrations ...Registration) (*Store, error) {
	store := &Store{sources: map[airspace.Source]*heldSource{}}

	var problems []error
	for _, registration := range registrations {
		for _, problem := range store.register(registration) {
			problems = append(problems, fmt.Errorf("register %q: %w", registration.Source, problem))
		}
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return store, nil
}

func (s *Store) register(registration Registration) []error {
	problems := registration.problems()
	if _, isRegistered := s.sources[registration.Source]; isRegistered {
		problems = append(problems, errors.New("source is already registered"))
	}
	held := &heldSource{registration: registration}
	held.last.Store(&Snapshot{}) // whose zero load reads as never loaded
	s.sources[registration.Source] = held
	return problems
}

// Read returns the last snapshot of source, and fails with ErrStale or ErrNeverLoaded unless
// it is fresh.
func (s *Store) Read(ctx context.Context, source airspace.Source) (Snapshot, error) {
	last, err := s.read(ctx, source)
	if err != nil {
		return Snapshot{}, fmt.Errorf("read %q: %w", source, err)
	}
	return last, nil
}

func (s *Store) read(ctx context.Context, source airspace.Source) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	held, isRegistered := s.sources[source]
	if !isRegistered {
		return Snapshot{}, ErrNeverLoaded
	}
	return held.read()
}

func (h *heldSource) read() (Snapshot, error) {
	last := h.last.Load()
	switch last.load.FreshnessAt(time.Now(), h.registration.MaximumAge) {
	case airspace.Fresh:
		return *last, nil
	case airspace.Stale:
		return Snapshot{}, ErrStale
	case airspace.NeverLoaded:
	}
	return Snapshot{}, ErrNeverLoaded
}

// Swap replaces the last snapshot of source with next, whole. It refuses one whose load is
// dated in the future, like an edition that hasn't taken effect, and one that repeats an ID,
// since a search resumed after that ID could skip an airspace. It doesn't check next against
// the source's MinimumCount or ShrinkThreshold, so its caller must first.
func (s *Store) Swap(ctx context.Context, source airspace.Source, next Snapshot) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("swap %q: %w", source, err)
	}
	held, isRegistered := s.sources[source]
	if !isRegistered {
		return fmt.Errorf("swap %q: source isn't registered", source)
	}
	if next.load.IsAheadOf(time.Now()) {
		return fmt.Errorf("swap %q: snapshot's load is dated in the future", source)
	}
	if next.repeatsAnID() {
		return fmt.Errorf("swap %q: %w", source, ErrRepeatedID)
	}
	held.last.Store(&next)
	return nil
}

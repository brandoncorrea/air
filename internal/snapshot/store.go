package snapshot

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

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
	registry Registry
	last     map[airspace.Source]*atomic.Pointer[Snapshot] // no key changes once NewStore returns
}

func NewStore(registrations ...Registration) (*Store, error) {
	registry, err := NewRegistry(registrations...)
	if err != nil {
		return nil, err
	}

	store := &Store{registry: registry, last: map[airspace.Source]*atomic.Pointer[Snapshot]{}}
	for _, registration := range registrations {
		last := new(atomic.Pointer[Snapshot])
		last.Store(&Snapshot{}) // whose zero load reads as never loaded
		store.last[registration.Source] = last
	}
	return store, nil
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
	var last Snapshot
	if held, isRegistered := s.last[source]; isRegistered {
		last = *held.Load()
	}
	if err := s.registry.CheckFresh(source, last.load); err != nil {
		return Snapshot{}, err
	}
	return last, nil
}

// Swap replaces the last snapshot of source with next, whole. It refuses one whose load is
// dated in the future, like an edition that hasn't taken effect, and one that repeats an ID,
// since a search resumed after that ID could skip an airspace. It doesn't check next against
// the source's MinimumCount or ShrinkThreshold, so its caller must first.
func (s *Store) Swap(ctx context.Context, source airspace.Source, next Snapshot) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("swap %q: %w", source, err)
	}
	if err := s.registry.CheckSwap(source, next.load); err != nil {
		return fmt.Errorf("swap %q: %w", source, err)
	}
	if next.repeatsAnID() {
		return fmt.Errorf("swap %q: %w", source, ErrRepeatedID)
	}
	s.last[source].Store(&next)
	return nil
}

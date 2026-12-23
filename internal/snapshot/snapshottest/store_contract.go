package snapshottest

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/snapshot"
)

// ReadStore is what TestReadAndSwap needs of a store.
type ReadStore interface {
	swapper
	Read(ctx context.Context, source airspace.Source) (snapshot.Snapshot, error)
}

// NewReadStore returns an empty store that knows each registered source.
type NewReadStore func(t *testing.T, registrations ...snapshot.Registration) ReadStore

// TestReadAndSwap holds a store to the contract every store's Read and Swap keep. Its readers
// race two swaps in each of racingRounds: the quicker a swap, the more it takes to catch a mix.
func TestReadAndSwap(t *testing.T, racingRounds int, newStore NewReadStore) {
	t.Helper()
	for name, test := range map[string]func(*testing.T, NewReadStore){
		"reading a source that never loaded is an error":                failsUntilLoaded,
		"reading a source returns its last snapshot alone":              readsTheLastAlone,
		"reading a stale source is an error that touches no other":      failsOnceStale,
		"an edition is read until its cycle ends":                       readsAnEditionForItsCycle,
		"a cancelled read fails":                                        failsACancelledRead,
		"a cancelled swap leaves the last snapshot in place":            keepsTheLastWhenCancelled,
		"a snapshot dated in the future is refused, and the last stays": refusesTheFuture,
		"a snapshot that repeats an ID is refused, and the last stays":  keepsTheLastWhenAnIDRepeats,
		"swapping in a source nobody registered fails":                  refusesAnUnregisteredSource,
	} {
		t.Run(name, func(t *testing.T) { test(t, newStore) })
	}
	t.Run("readers during a swap see one snapshot whole", func(t *testing.T) {
		neverMixesSnapshots(t, racingRounds, newStore)
	})
}

func failsUntilLoaded(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t))

	for name, source := range map[string]airspace.Source{
		"registered, and not loaded yet":    "faa-tfr",
		"required, with nothing to load it": "faa-uas-restrictions",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := store.Read(t.Context(), source)

			require.ErrorIs(t, err, snapshot.ErrNeverLoaded)
			require.EqualError(t, err, fmt.Sprintf("read %q: source has never loaded", source))
		})
	}
}

func readsTheLastAlone(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t), UASRestrictions(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"), StadiumTFR(t, "6/4824"))
	load(t, store, "faa-uas-restrictions", BaseRestriction(t, "Norfolk"))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4824"), StadiumTFR(t, "6/4901"))

	requireLast(t, store, "faa-tfr", "6/4824", "6/4901")
	requireLast(t, store, "faa-uas-restrictions", "Norfolk")
}

func failsOnceStale(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t), UASRestrictions(t))
	anHourAgo := airspace.NewLoad(time.Now().Add(-time.Hour)) //nomutant:invert-negatives test support: each store's tests cover it
	swap(t, store, "faa-tfr", anHourAgo, "6/4823")
	load(t, store, "faa-uas-restrictions", BaseRestriction(t, "Norfolk"))

	_, err := store.Read(t.Context(), "faa-tfr")

	require.ErrorIs(t, err, snapshot.ErrStale)
	require.EqualError(t, err, `read "faa-tfr": source is stale`)
	requireLast(t, store, "faa-uas-restrictions", "Norfolk")
}

func readsAnEditionForItsCycle(t *testing.T, newStore NewReadStore) {
	store := newStore(t, ClassAirspace(t))
	now := time.Now()

	lastEdition := EditionLoad(t, now.Add(-Cycle)) //nomutant:invert-negatives test support: each store's tests cover it
	swap(t, store, "faa-class-airspace", lastEdition, "last edition")
	_, err := store.Read(t.Context(), "faa-class-airspace")
	require.ErrorIs(t, err, snapshot.ErrStale)

	swap(t, store, "faa-class-airspace", EditionLoad(t, now), "next edition")
	requireLast(t, store, "faa-class-airspace", "next edition")
}

func neverMixesSnapshots(t *testing.T, racingRounds int, newStore NewReadStore) {
	store := newStore(t, TFRs(t))
	// A database keeps microseconds.
	loaded := airspace.NewLoad(time.Now().Truncate(time.Microsecond))
	loadedBefore := airspace.NewLoad(loaded.LastCheck().Add(-time.Minute)) //nomutant:invert-negatives test support: each store's tests cover it
	identifiers := map[airspace.Load][]string{
		loadedBefore: {"6/4823", "6/4824", "6/4825"},
		loaded:       {"6/4901", "6/4902"},
	}
	one := snapshot.New(loadedBefore, StadiumTFRs(t, identifiers[loadedBefore]...))
	other := snapshot.New(loaded, StadiumTFRs(t, identifiers[loaded]...))
	require.NoError(t, store.Swap(t.Context(), "faa-tfr", one))

	var swapped atomic.Bool
	var readers sync.WaitGroup
	defer readers.Wait()
	defer swapped.Store(true)
	for range 4 {
		readers.Go(func() {
			for !swapped.Load() {
				last, err := store.Read(t.Context(), "faa-tfr")
				assert.NoError(t, err)
				assert.Contains(t, identifiers, last.Load())
				assert.Equal(t, identifiers[last.Load()], SourceIdentifiers(last))
			}
		})
	}
	for range racingRounds {
		require.NoError(t, store.Swap(t.Context(), "faa-tfr", other))
		require.NoError(t, store.Swap(t.Context(), "faa-tfr", one))
	}
}

func failsACancelledRead(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := store.Read(ctx, "faa-tfr")

	require.ErrorIs(t, err, context.Canceled)
}

func keepsTheLastWhenCancelled(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := store.Swap(ctx, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), nil))

	require.ErrorIs(t, err, context.Canceled)
	requireLast(t, store, "faa-tfr", "6/4823")
}

func refusesTheFuture(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))

	err := store.Swap(t.Context(), "faa-tfr", snapshot.New(
		airspace.NewLoad(time.Now().Add(time.Hour)), StadiumTFRs(t, "6/4824")))

	require.EqualError(t, err, `swap "faa-tfr": snapshot's load is dated in the future`)
	requireLast(t, store, "faa-tfr", "6/4823")
}

func keepsTheLastWhenAnIDRepeats(t *testing.T, newStore NewReadStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))

	err := store.Swap(t.Context(), "faa-tfr", snapshot.New(
		airspace.NewLoad(time.Now()), StadiumTFRs(t, "6/4824", "6/4824")))

	require.ErrorIs(t, err, snapshot.ErrRepeatedID)
	require.EqualError(t, err, `swap "faa-tfr": two airspaces share an ID`)
	requireLast(t, store, "faa-tfr", "6/4823")
}

func refusesAnUnregisteredSource(t *testing.T, newStore NewReadStore) {
	err := newStore(t).Swap(t.Context(), "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), nil))

	require.EqualError(t, err, `swap "faa-tfr": source isn't registered`)
}

// swap replaces the last snapshot of source with one TFR, loaded as loadedAs says.
func swap(
	t *testing.T, store ReadStore, source airspace.Source, loadedAs airspace.Load, identifier string,
) {
	t.Helper()
	require.NoError(t, store.Swap(t.Context(), source,
		snapshot.New(loadedAs, StadiumTFRs(t, identifier))))
}

// requireLast checks the source's identifiers, in order, of what store last holds from source.
func requireLast(
	t *testing.T, store ReadStore, source airspace.Source, sourceIdentifiersInOrder ...string,
) {
	t.Helper()
	last, err := store.Read(t.Context(), source)
	require.NoError(t, err)
	require.Equal(t, sourceIdentifiersInOrder, SourceIdentifiers(last))
}

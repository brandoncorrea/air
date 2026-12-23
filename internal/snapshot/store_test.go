package snapshot_test

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestReadingASourceThatNeverLoadedIsAnError(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))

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

func TestReadingASourceReturnsItsLastSnapshotAlone(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4823", "6/4824")))
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4824", "6/4901")))

	last, err := store.Read(t.Context(), "faa-tfr")

	require.NoError(t, err)
	require.Equal(t, []string{"6/4824", "6/4901"}, sourceIdentifiers(last))
}

func TestReadingAStaleSourceIsAnErrorThatTouchesNoOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newStore(t, snapshottest.TFRs(t), classAirspace(t))
		loaded := time.Now()
		swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(loaded), airspaces(t, "6/4823")))
		swap(t, store, "faa-class-airspace", snapshot.New(editionLoad(t, loaded), airspaces(t, "ORF")))

		time.Sleep(time.Hour)

		_, err := store.Read(t.Context(), "faa-tfr")
		require.ErrorIs(t, err, snapshot.ErrStale)
		require.EqualError(t, err, `read "faa-tfr": source is stale`)
		_, err = store.Read(t.Context(), "faa-class-airspace")
		require.NoError(t, err)
	})
}

// The next edition can't be loaded before it takes effect, when the last one goes stale.
func TestAnEditionFetchedAheadIsReadFromTheInstantItTakesEffect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newStore(t, classAirspace(t))
		swap(t, store, "faa-class-airspace",
			snapshot.New(editionLoad(t, time.Now()), airspaces(t, "last edition")))
		nextEdition := time.Now().Add(cycle)
		fetchedAhead := airspaces(t, "next edition")

		time.Sleep(cycle)
		_, err := store.Read(t.Context(), "faa-class-airspace")
		require.ErrorIs(t, err, snapshot.ErrStale)
		swap(t, store, "faa-class-airspace", snapshot.New(editionLoad(t, nextEdition), fetchedAhead))

		next, err := store.Read(t.Context(), "faa-class-airspace")
		require.NoError(t, err)
		require.Equal(t, []string{"next edition"}, sourceIdentifiers(next))
	})
}

func TestAnEditionSwappedInBeforeItTakesEffectLeavesTheLastInPlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newStore(t, classAirspace(t))
		swap(t, store, "faa-class-airspace",
			snapshot.New(editionLoad(t, time.Now()), airspaces(t, "last edition")))
		nextEdition := time.Now().Add(cycle)

		time.Sleep(cycle - time.Nanosecond)
		err := store.Swap(t.Context(), "faa-class-airspace",
			snapshot.New(editionLoad(t, nextEdition), airspaces(t, "next edition")))

		require.EqualError(t, err, `swap "faa-class-airspace": snapshot's load is dated in the future`)
		last, err := store.Read(t.Context(), "faa-class-airspace")
		require.NoError(t, err)
		require.Equal(t, []string{"last edition"}, sourceIdentifiers(last))
	})
}

func TestASnapshotKeepsItsAirspacesWhenTheSliceItWasBuiltFromChanges(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))
	loaded := airspaces(t, "6/4823", "6/4824")
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), loaded))

	loaded[0] = loaded[1]

	last, err := store.Read(t.Context(), "faa-tfr")
	require.NoError(t, err)
	require.Equal(t, []string{"6/4823", "6/4824"}, sourceIdentifiers(last))
}

func TestReadersDuringASwapSeeOneSnapshotWhole(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))
	one, other := []string{"6/4823", "6/4824", "6/4825"}, []string{"6/4901", "6/4902"}
	now := airspace.NewLoad(time.Now())
	oneSnapshot := snapshot.New(now, airspaces(t, one...))
	otherSnapshot := snapshot.New(now, airspaces(t, other...))
	swap(t, store, "faa-tfr", oneSnapshot)

	var swapped atomic.Bool
	var readers sync.WaitGroup
	defer readers.Wait()
	defer swapped.Store(true)
	for range 4 {
		readers.Go(func() {
			for !swapped.Load() {
				last, err := store.Read(t.Context(), "faa-tfr")
				assert.NoError(t, err)
				assert.Contains(t, [][]string{one, other}, sourceIdentifiers(last))
			}
		})
	}
	for range 500 {
		swap(t, store, "faa-tfr", otherSnapshot)
		swap(t, store, "faa-tfr", oneSnapshot)
	}
}

func TestACancelledReadFails(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := newStore(t, snapshottest.TFRs(t)).Read(ctx, "faa-tfr")

	require.ErrorIs(t, err, context.Canceled)
}

func TestACancelledSwapLeavesTheLastSnapshotInPlace(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4823")))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := store.Swap(ctx, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), nil))

	require.ErrorIs(t, err, context.Canceled)
	last, err := store.Read(t.Context(), "faa-tfr")
	require.NoError(t, err)
	require.Equal(t, []string{"6/4823"}, sourceIdentifiers(last))
}

func TestSwappingInASourceNobodyRegisteredFails(t *testing.T) {
	err := newStore(t).Swap(t.Context(), "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), nil))

	require.EqualError(t, err, `swap "faa-tfr": source isn't registered`)
}

func TestSwappingInARepeatedIDNamesItsSource(t *testing.T) {
	err := newStore(t, snapshottest.TFRs(t)).Swap(t.Context(), "faa-tfr",
		snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4823", "6/4823")))

	require.EqualError(t, err, `swap "faa-tfr": two airspaces share an ID`)
}

func newStore(t *testing.T, registrations ...snapshot.Registration) *snapshot.Store {
	t.Helper()
	store, err := snapshot.NewStore(registrations...)
	require.NoError(t, err)
	return store
}

func swap(t *testing.T, store *snapshot.Store, source airspace.Source, next snapshot.Snapshot) {
	t.Helper()
	require.NoError(t, store.Swap(t.Context(), source, next))
}

// sourceIdentifiers are sorted, since a snapshot orders its airspaces by ID.
func sourceIdentifiers(s snapshot.Snapshot) []string {
	var identifiers []string
	for a := range s.Airspaces() {
		identifiers = append(identifiers, a.Provenance().SourceIdentifier)
	}
	slices.Sort(identifiers)
	return identifiers
}

// airspaces are TFRs that differ only in their source's identifiers.
func airspaces(t *testing.T, sourceIdentifiers ...string) []airspace.Airspace {
	t.Helper()
	var built []airspace.Airspace
	for _, sourceIdentifier := range sourceIdentifiers {
		built = append(built, snapshottest.StadiumTFR(t, sourceIdentifier))
	}
	return built
}

const cycle = 28 * 24 * time.Hour

// classAirspace is a source that publishes an edition each cycle.
func classAirspace(t *testing.T) snapshot.Registration {
	t.Helper()
	registration := snapshottest.TFRs(t)
	registration.Source = "faa-class-airspace"
	registration.MaximumAge = airspace.NewCycleMaximumAge(2*cycle, cycle)
	return registration
}

// editionLoad loads an edition the moment it takes effect.
func editionLoad(t *testing.T, edition time.Time) airspace.Load {
	t.Helper()
	load, err := airspace.NewEditionLoad(edition, edition)
	require.NoError(t, err)
	return load
}

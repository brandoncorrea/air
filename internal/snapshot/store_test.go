package snapshot_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestReadAndSwapKeepTheContractOfEveryStore(t *testing.T) {
	snapshottest.TestReadAndSwap(t, 500,
		func(t *testing.T, registrations ...snapshot.Registration) snapshottest.ReadStore {
			t.Helper()
			return newStore(t, registrations...)
		})
}

// The next edition can't be loaded before it takes effect, when the last one goes stale.
func TestAnEditionFetchedAheadIsReadFromTheInstantItTakesEffect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newStore(t, snapshottest.ClassAirspace(t))
		swap(t, store, "faa-class-airspace", snapshot.New(
			snapshottest.EditionLoad(t, time.Now()), snapshottest.StadiumTFRs(t, "last edition")))
		nextEdition := time.Now().Add(snapshottest.Cycle)
		fetchedAhead := snapshottest.StadiumTFRs(t, "next edition")

		time.Sleep(snapshottest.Cycle)
		_, err := store.Read(t.Context(), "faa-class-airspace")
		require.ErrorIs(t, err, snapshot.ErrStale)
		swap(t, store, "faa-class-airspace",
			snapshot.New(snapshottest.EditionLoad(t, nextEdition), fetchedAhead))

		next, err := store.Read(t.Context(), "faa-class-airspace")
		require.NoError(t, err)
		require.Equal(t, []string{"next edition"}, snapshottest.SourceIdentifiers(next))
	})
}

func TestASnapshotKeepsItsAirspacesWhenTheSliceItWasBuiltFromChanges(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))
	loaded := snapshottest.StadiumTFRs(t, "6/4823", "6/4824")
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), loaded))

	loaded[0] = loaded[1]

	last, err := store.Read(t.Context(), "faa-tfr")
	require.NoError(t, err)
	require.Equal(t, []string{"6/4823", "6/4824"}, snapshottest.SourceIdentifiers(last))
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

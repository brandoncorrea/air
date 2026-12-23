package snapshot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

func TestSearchKeepsTheContractOfEveryStore(t *testing.T) {
	snapshottest.TestSearch(t,
		func(t *testing.T, registrations ...snapshot.Registration) snapshottest.SearchedStore {
			t.Helper()
			return newStore(t, registrations...)
		})
}

func TestAFailedSearchNamesItsSource(t *testing.T) {
	store := newStore(t, snapshottest.TFRs(t))

	for _, err := range store.Search(t.Context(), snapshot.Query{Source: "faa-tfr"}) {
		require.EqualError(t, err, `search "faa-tfr": source has never loaded`)
		return
	}
	require.Fail(t, "the search ended without an error")
}

package snapshottest

import (
	"context"
	"fmt"
	"iter"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/airspace/airspacetest"
	"bwawan.com/air/internal/snapshot"
)

// SearchedStore is what TestSearch needs of a store.
type SearchedStore interface {
	swapper
	Search(ctx context.Context, query snapshot.Query) iter.Seq2[airspace.Airspace, error]
}

type swapper interface {
	Swap(ctx context.Context, source airspace.Source, next snapshot.Snapshot) error
}

// NewStore returns an empty store that knows each registered source.
type NewStore func(t *testing.T, registrations ...snapshot.Registration) SearchedStore

// TestSearch holds a store to the contract every store's Search keeps.
func TestSearch(t *testing.T, newStore NewStore) {
	t.Helper()
	for name, test := range map[string]func(*testing.T, NewStore){
		"a search finds the airspaces of its source alone":                    findsItsSourceAlone,
		"a search finds an airspace that shares any point with its box":       findsWhatSharesAPoint,
		"a search doesn't find an airspace apart from its box":                leavesOutWhatIsApart,
		"a search yields every match, in order of ID":                         yieldsEveryMatchInOrder,
		"an empty page means no match is left":                                leavesNoMatchBehindAnEmptyPage,
		"a search underway during a swap keeps to one snapshot":               keepsToOneSnapshot,
		"airspaces that share an ID are refused, since a page could hide one": refusesARepeatedID,
		"a search cut short by its context ends in an error":                  failsOnceCancelled,
		"searching a source that can't vouch for an answer is an error":       failsUnlessFresh,
	} {
		t.Run(name, func(t *testing.T) { test(t, newStore) })
	}
}

func findsItsSourceAlone(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t), UASRestrictions(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))
	load(t, store, "faa-uas-restrictions", BaseRestriction(t, "Norfolk"))

	found := search(t, store, snapshot.Query{Source: "faa-tfr", Box: overVirginia(t)})

	require.Equal(t, []string{"6/4823"}, found)
}

func findsWhatSharesAPoint(t *testing.T, newStore NewStore) {
	large := airspace.Polygon{airspacetest.Ring(t, -80, 36, -70, 36, -70, 42, -80, 42, -80, 36)}
	westOfAntimeridian := airspace.Polygon{airspacetest.Ring(t, 175, 50, 180, 50, 180, 55, 175, 50)}
	eastOfAntimeridian := airspace.Polygon{airspacetest.Ring(t, -180, 50, -175, 50, -180, 55, -180, 50)}

	for name, tc := range map[string]struct {
		polygon airspace.Polygon
		box     airspace.BoundingBox
	}{
		"a box inside a large airspace, with no vertex in it": {
			large, airspacetest.Box(t, -76, 38, -75, 39),
		},
		"a box that touches an edge": {
			large, airspacetest.Box(t, -82, 38, -80, 39),
		},
		"a box whose west is greater than its east, over an airspace on its west": {
			westOfAntimeridian, airspacetest.Box(t, 178, 51, -170, 52),
		},
		"a box whose west is greater than its east, over an airspace on its east": {
			eastOfAntimeridian, airspacetest.Box(t, 170, 51, -178, 52),
		},
		"a box that ends at 180° and an airspace that starts at -180°": {
			eastOfAntimeridian, airspacetest.Box(t, 170, 51, 180, 52),
		},
		"a box that starts at -180° and an airspace that ends at 180°": {
			westOfAntimeridian, airspacetest.Box(t, -180, 51, -170, 52),
		},
	} {
		t.Run(name, func(t *testing.T) {
			store := newStore(t, TFRs(t))
			load(t, store, "faa-tfr", StadiumTFR(t, "6/4823", tc.polygon))

			found := search(t, store, snapshot.Query{Source: "faa-tfr", Box: tc.box})

			require.Equal(t, []string{"6/4823"}, found)
		})
	}
}

func leavesOutWhatIsApart(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823", withAHole(t)))

	for name, box := range map[string]airspace.BoundingBox{
		"a box inside its hole": airspacetest.Box(t, -77.2, 38.9, -77, 39.1),
		"a box to its south":    airspacetest.Box(t, -78, 35, -76, 36),
		"a box whose west is greater than its east, on the far side of the earth": airspacetest.Box(
			t, 170, 30, -170, 50),
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, search(t, store, snapshot.Query{Source: "faa-tfr", Box: box}))
		})
	}
}

func yieldsEveryMatchInOrder(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	query, matches := loadMatchesAmongNearMisses(t, store)

	var found []airspace.ID
	for a, err := range store.Search(t.Context(), query) {
		require.NoError(t, err)
		found = append(found, a.ID())
	}

	require.Equal(t, slices.Sorted(slices.Values(matches)), found)
}

func leavesNoMatchBehindAnEmptyPage(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	query, matches := loadMatchesAmongNearMisses(t, store)

	var found []airspace.ID
	for range len(matches) {
		page := firstPage(t, store, query, 3)
		if len(page) == 0 {
			break
		}
		found = append(found, page...)
		query.After = page[len(page)-1]
	}

	require.ElementsMatch(t, matches, found)
}

func keepsToOneSnapshot(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"), StadiumTFR(t, "6/4824"))

	var found []string
	query := snapshot.Query{Source: "faa-tfr", Box: overVirginia(t)}
	for a, err := range store.Search(t.Context(), query) {
		require.NoError(t, err)
		found = append(found, a.Provenance().SourceIdentifier)
		load(t, store, "faa-tfr", StadiumTFR(t, "6/4901"))
	}

	require.ElementsMatch(t, []string{"6/4823", "6/4824"}, found)
}

func refusesARepeatedID(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"))

	err := store.Swap(t.Context(), "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()),
		[]airspace.Airspace{
			StadiumTFR(t, "6/4824"), StadiumTFR(t, "6/4901"), StadiumTFR(t, "6/4824"),
		}))

	require.ErrorIs(t, err, snapshot.ErrRepeatedID)
	found := search(t, store, snapshot.Query{Source: "faa-tfr", Box: overVirginia(t)})
	require.Equal(t, []string{"6/4823"}, found)
}

func failsOnceCancelled(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t))
	load(t, store, "faa-tfr", StadiumTFR(t, "6/4823"), StadiumTFR(t, "6/4824"))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var errs []error
	for _, err := range store.Search(ctx, snapshot.Query{Source: "faa-tfr", Box: overVirginia(t)}) {
		errs = append(errs, err)
		cancel()
	}

	require.Len(t, errs, 2)
	require.NoError(t, errs[0])
	require.ErrorIs(t, errs[1], context.Canceled)
}

func failsUnlessFresh(t *testing.T, newStore NewStore) {
	store := newStore(t, TFRs(t), UASRestrictions(t))
	anHourAgo := airspace.NewLoad(time.Now().Add(-time.Hour))
	require.NoError(t, store.Swap(t.Context(), "faa-tfr",
		snapshot.New(anHourAgo, []airspace.Airspace{StadiumTFR(t, "6/4823")})))

	for name, tc := range map[string]struct {
		source airspace.Source
		want   error
	}{
		"stale":                             {"faa-tfr", snapshot.ErrStale},
		"registered, and not loaded yet":    {"faa-uas-restrictions", snapshot.ErrNeverLoaded},
		"required, with nothing to load it": {"faa-class-airspace", snapshot.ErrNeverLoaded},
	} {
		t.Run(name, func(t *testing.T) {
			err := requireOnlyAnError(t, store.Search(t.Context(),
				snapshot.Query{Source: tc.source, Box: overVirginia(t)}))

			require.ErrorIs(t, err, tc.want)
		})
	}
}

func load(
	t *testing.T, store swapper, source airspace.Source, airspaces ...airspace.Airspace,
) {
	t.Helper()
	require.NoError(t, store.Swap(t.Context(), source,
		snapshot.New(airspace.NewLoad(time.Now()), airspaces)))
}

// search returns the source's identifier for each airspace found.
func search(t *testing.T, store SearchedStore, query snapshot.Query) []string {
	t.Helper()
	var found []string
	for a, err := range store.Search(t.Context(), query) {
		require.NoError(t, err)
		found = append(found, a.Provenance().SourceIdentifier)
	}
	return found
}

// loadMatchesAmongNearMisses loads as many airspaces that only their bounding boxes match as
// ones that query does, and returns the IDs of those.
func loadMatchesAmongNearMisses(t *testing.T, store SearchedStore) (snapshot.Query, []airspace.ID) {
	t.Helper()
	filled := airspace.Polygon{withAHole(t)[0]}
	var airspaces []airspace.Airspace
	var matches []airspace.ID
	for i := range 10 {
		match := StadiumTFR(t, fmt.Sprint("match ", i), filled)
		nearMiss := StadiumTFR(t, fmt.Sprint("near miss ", i), withAHole(t))
		airspaces = append(airspaces, match, nearMiss)
		matches = append(matches, match.ID())
	}
	load(t, store, "faa-tfr", airspaces...)

	inTheHole := airspacetest.Box(t, -77.2, 38.9, -77, 39.1)
	return snapshot.Query{Source: "faa-tfr", Box: inTheHole}, matches
}

func firstPage(
	t *testing.T, store SearchedStore, query snapshot.Query, size int,
) []airspace.ID {
	t.Helper()
	var page []airspace.ID
	for a, err := range store.Search(t.Context(), query) {
		require.NoError(t, err)
		page = append(page, a.ID())
		if len(page) == size {
			break
		}
	}
	return page
}

// requireOnlyAnError returns the error that results give in place of any airspace.
func requireOnlyAnError(t *testing.T, results iter.Seq2[airspace.Airspace, error]) error {
	t.Helper()
	var errs []error
	for _, err := range results {
		errs = append(errs, err)
	}
	require.Len(t, errs, 1)
	return errs[0]
}

func withAHole(t *testing.T) airspace.Polygon {
	t.Helper()
	return airspace.Polygon{
		airspacetest.Ring(t, -78, 38, -76, 38, -76, 40, -78, 40, -78, 38),
		airspacetest.Ring(t, -77.5, 38.5, -77.5, 39.5, -76.5, 39.5, -76.5, 38.5, -77.5, 38.5),
	}
}

func overVirginia(t *testing.T) airspace.BoundingBox {
	t.Helper()
	return airspacetest.Box(t, -78, 37, -76, 39)
}

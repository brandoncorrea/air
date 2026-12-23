package snapshot_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/snapshot"
)

func TestReadingASourceThatNeverLoadedIsAnError(t *testing.T) {
	store := newStore(t, tfrs(t))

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
	store := newStore(t, tfrs(t))
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4823", "6/4824")))
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), airspaces(t, "6/4824", "6/4901")))

	last, err := store.Read(t.Context(), "faa-tfr")

	require.NoError(t, err)
	require.Equal(t, []string{"6/4824", "6/4901"}, sourceIdentifiers(last))
}

func TestReadingAStaleSourceIsAnErrorThatTouchesNoOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := newStore(t, tfrs(t), classAirspace(t))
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
	store := newStore(t, tfrs(t))
	loaded := airspaces(t, "6/4823", "6/4824")
	swap(t, store, "faa-tfr", snapshot.New(airspace.NewLoad(time.Now()), loaded))

	loaded[0] = loaded[1]

	last, err := store.Read(t.Context(), "faa-tfr")
	require.NoError(t, err)
	require.Equal(t, []string{"6/4823", "6/4824"}, sourceIdentifiers(last))
}

func TestReadersDuringASwapSeeOneSnapshotWhole(t *testing.T) {
	store := newStore(t, tfrs(t))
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

	_, err := newStore(t, tfrs(t)).Read(ctx, "faa-tfr")

	require.ErrorIs(t, err, context.Canceled)
}

func TestACancelledSwapLeavesTheLastSnapshotInPlace(t *testing.T) {
	store := newStore(t, tfrs(t))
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

func sourceIdentifiers(s snapshot.Snapshot) []string {
	var identifiers []string
	for a := range s.Airspaces() {
		identifiers = append(identifiers, a.Provenance().SourceIdentifier)
	}
	return identifiers
}

// airspaces are TFRs that differ only in their source's identifiers.
func airspaces(t *testing.T, sourceIdentifiers ...string) []airspace.Airspace {
	t.Helper()
	definition := stadiumTFR(t)
	now := time.Now()

	var built []airspace.Airspace
	for _, sourceIdentifier := range sourceIdentifiers {
		tfr, err := airspace.New(definition, airspace.Provenance{
			Source:           "faa-tfr",
			SourceIdentifier: sourceIdentifier,
			EffectiveDate:    now,
			LoadedAt:         now,
		})
		require.NoError(t, err)
		built = append(built, tfr)
	}
	return built
}

// stadiumTFR takes effect in an hour, for four hours.
func stadiumTFR(t *testing.T) airspace.Definition {
	t.Helper()
	boundary, err := airspace.NewLateralBoundary(
		[]airspace.Polygon{triangle(t)}, airspace.BoundarySizeLimits{})
	require.NoError(t, err)
	verticalLimits, err := airspace.NewVerticalLimits(airspace.Surface(), airspace.UnlimitedCeiling())
	require.NoError(t, err)
	start := time.Now().Add(time.Hour)
	effectiveWindow, err := airspace.NewWindow(start, airspace.EndsAt(start.Add(4*time.Hour)))
	require.NoError(t, err)

	return airspace.Definition{
		Kind:            airspace.TFR,
		LateralBoundary: boundary,
		VerticalLimits:  verticalLimits,
		EffectiveWindow: effectiveWindow,
	}
}

// tfrs is a source that publishes no editions.
func tfrs(t *testing.T) snapshot.Registration {
	t.Helper()
	return snapshot.Registration{
		Source:          "faa-tfr",
		MaximumAge:      airspace.NewMaximumAge(time.Hour),
		MinimumCount:    20,
		ShrinkThreshold: 0.2,
		Coverage:        virginia(t),
	}
}

const cycle = 28 * 24 * time.Hour

// classAirspace is a source that publishes an edition each cycle.
func classAirspace(t *testing.T) snapshot.Registration {
	t.Helper()
	registration := tfrs(t)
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

func virginia(t *testing.T) airspace.Coverage {
	t.Helper()
	coverage, err := airspace.NewCoverage([]airspace.Polygon{triangle(t)})
	require.NoError(t, err)
	return coverage
}

func triangle(t *testing.T) airspace.Polygon {
	t.Helper()
	var corners airspace.LinearRing
	for _, corner := range []struct {
		longitude airspace.Longitude
		latitude  airspace.Latitude
	}{{-78, 37}, {-76, 37}, {-77, 39}, {-78, 37}} {
		position, err := airspace.NewPosition(corner.longitude, corner.latitude)
		require.NoError(t, err)
		corners = append(corners, position)
	}
	return airspace.Polygon{corners}
}

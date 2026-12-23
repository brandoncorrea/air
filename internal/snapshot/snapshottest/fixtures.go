// Package snapshottest holds what every store of snapshots is tested with.
package snapshottest

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/airspace/airspacetest"
	"bwawan.com/air/internal/snapshot"
)

// TFRs is a source that publishes no editions, and is stale an hour after its last check.
func TFRs(t testing.TB) snapshot.Registration {
	t.Helper()
	coverage, err := airspace.NewCoverage([]airspace.Polygon{virginia(t)})
	require.NoError(t, err)
	return snapshot.Registration{
		Source:          "faa-tfr",
		MaximumAge:      airspace.NewMaximumAge(time.Hour),
		MinimumCount:    20,
		ShrinkThreshold: 0.2,
		Coverage:        coverage,
	}
}

// UASRestrictions is a source apart from TFRs, and like it in all but name.
func UASRestrictions(t testing.TB) snapshot.Registration {
	t.Helper()
	registration := TFRs(t)
	registration.Source = "faa-uas-restrictions"
	return registration
}

// Cycle is how long each edition of ClassAirspace is in effect.
const Cycle = 28 * 24 * time.Hour //nomutant:arithmetic-base test support: each store's tests cover it

// ClassAirspace is a source that publishes an edition each Cycle.
func ClassAirspace(t testing.TB) snapshot.Registration {
	t.Helper()
	registration := TFRs(t)
	registration.Source = "faa-class-airspace"
	registration.MaximumAge = airspace.NewCycleMaximumAge(2*Cycle, Cycle) //nomutant:arithmetic-base test support: each store's tests cover it
	return registration
}

// EditionLoad loads an edition the moment it takes effect.
func EditionLoad(t testing.TB, edition time.Time) airspace.Load {
	t.Helper()
	load, err := airspace.NewEditionLoad(edition, edition)
	require.NoError(t, err)
	return load
}

// StadiumTFR takes effect in an hour, for four hours. It lies over Virginia unless polygons
// say where.
func StadiumTFR(
	t testing.TB, sourceIdentifier string, polygons ...airspace.Polygon,
) airspace.Airspace {
	t.Helper()
	if len(polygons) == 0 {
		polygons = []airspace.Polygon{virginia(t)}
	}
	start := time.Now().Add(time.Hour)
	effectiveWindow, err := airspace.NewWindow(start, airspace.EndsAt(start.Add(4*time.Hour)))
	require.NoError(t, err)

	tfr, err := airspace.New(airspace.Definition{
		Kind:            airspace.TFR,
		LateralBoundary: boundary(t, polygons),
		VerticalLimits:  surfaceToUnlimited(t),
		EffectiveWindow: effectiveWindow,
	}, loadedNow("faa-tfr", sourceIdentifier))
	require.NoError(t, err)
	return tfr
}

// StadiumTFRs differ only in their source's identifiers.
func StadiumTFRs(t testing.TB, sourceIdentifiers ...string) []airspace.Airspace {
	t.Helper()
	var tfrs []airspace.Airspace
	for _, sourceIdentifier := range sourceIdentifiers {
		tfrs = append(tfrs, StadiumTFR(t, sourceIdentifier))
	}
	return tfrs
}

// BaseRestriction stands over a military base in Virginia.
func BaseRestriction(t testing.TB, sourceIdentifier string) airspace.Airspace {
	t.Helper()
	effectiveWindow, err := airspace.NewWindow(time.Now(), airspace.UntilFurtherNotice())
	require.NoError(t, err)

	restriction, err := airspace.New(airspace.Definition{
		Kind:            airspace.NationalSecurityUASRestriction,
		LateralBoundary: boundary(t, []airspace.Polygon{virginia(t)}),
		VerticalLimits:  surfaceToUnlimited(t),
		EffectiveWindow: effectiveWindow,
	}, loadedNow("faa-uas-restrictions", sourceIdentifier))
	require.NoError(t, err)
	return restriction
}

// SourceIdentifiers are sorted, since a snapshot orders its airspaces by ID.
func SourceIdentifiers(s snapshot.Snapshot) []string {
	var identifiers []string
	for a := range s.Airspaces() {
		identifiers = append(identifiers, a.Provenance().SourceIdentifier)
	}
	slices.Sort(identifiers)
	return identifiers
}

func loadedNow(source airspace.Source, sourceIdentifier string) airspace.Provenance {
	now := time.Now()
	return airspace.Provenance{
		Source:           source,
		SourceIdentifier: sourceIdentifier,
		EffectiveDate:    now,
		LoadedAt:         now,
	}
}

func boundary(t testing.TB, polygons []airspace.Polygon) airspace.LateralBoundary {
	t.Helper()
	b, err := airspace.NewLateralBoundary(polygons, airspace.BoundarySizeLimits{})
	require.NoError(t, err)
	return b
}

func surfaceToUnlimited(t testing.TB) airspace.VerticalLimits {
	t.Helper()
	limits, err := airspace.NewVerticalLimits(airspace.Surface(), airspace.UnlimitedCeiling())
	require.NoError(t, err)
	return limits
}

func virginia(t testing.TB) airspace.Polygon {
	t.Helper()
	return airspace.Polygon{airspacetest.Ring(t, -78, 37, -76, 37, -77, 39, -78, 37)}
}

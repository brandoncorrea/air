// Package snapshottest holds what every store of snapshots is tested with.
package snapshottest

import (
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

package airspace_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

func TestContainsAQueryWhollyInsideItsCoverage(t *testing.T) {
	coverage := unitedStates(t)

	for name, query := range map[string]edges{
		"a query inside the first polygon is contained": {-100, 35, -95, 40},
		"a query inside another polygon is contained":   {-66.5, 18, -66, 18.4},
		"a point on the coverage's edge is contained":   {-100, 30, -100, 30},
	} {
		t.Run(name, func(t *testing.T) {
			require.True(t, contains(t, coverage, query))
		})
	}
}

func TestDoesNotContainAQueryThatLeavesItsCoverage(t *testing.T) {
	coverage := unitedStates(t)

	for name, query := range map[string]edges{
		"a query over Toronto, between the covered polygons, isn't contained": {
			-79.6, 43.55, -79.2, 43.85,
		},
		"a query whose corners are all inside, but not its middle, isn't contained": {
			-85, 41, -72, 45.5,
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.False(t, contains(t, coverage, query))
		})
	}
}

func TestContainsAQueryAcrossTheAntimeridianOnlyWhenBothSidesAreCovered(t *testing.T) {
	aleutians := newCoverage(t,
		airspace.Polygon{ring(t, 172, 50, 180, 50, 180, 54, 172, 54, 172, 50)},
		airspace.Polygon{ring(t, -180, 50, -165, 50, -165, 54, -180, 54, -180, 50)},
	)

	for name, tc := range map[string]struct {
		query edges
		want  bool
	}{
		"covered on both sides":            {edges{175, 51, -170, 53}, true},
		"leaving the coverage to the west": {edges{170, 51, -170, 53}, false},
		"leaving the coverage to the east": {edges{175, 51, -160, 53}, false},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, contains(t, aleutians, tc.query))
		})
	}
}

func TestACoverageNobodySetContainsNothing(t *testing.T) {
	require.False(t, contains(t, airspace.Coverage{}, edges{-100, 35, -95, 40}))
}

func TestTellsACoverageNobodySet(t *testing.T) {
	require.True(t, airspace.Coverage{}.IsUnset())
	require.False(t, unitedStates(t).IsUnset())
}

func TestRejectsACoverageWithoutAWellDefinedInside(t *testing.T) {
	crossesItself := ring(t, -78, 38, -76, 40, -76, 38, -78, 41, -78, 38)

	_, err := airspace.NewCoverage([]airspace.Polygon{{crossesItself}})

	require.ErrorContains(t, err, "coverage: lateral boundary has no well-defined inside: ")
}

func contains(t *testing.T, coverage airspace.Coverage, query edges) bool {
	t.Helper()
	contained, err := coverage.Contains(boundingBox(t, query))
	require.NoError(t, err)
	return contained
}

// unitedStates is a rough outline that leaves out southern Ontario, and Puerto Rico.
func unitedStates(t *testing.T) airspace.Coverage {
	t.Helper()
	return newCoverage(t,
		airspace.Polygon{ring(t, -124, 30, -70, 30, -70, 47, -75, 45, -79, 43, -83, 42, -83, 46,
			-95, 49, -124, 49, -124, 30)},
		airspace.Polygon{ring(t, -67.5, 17.5, -65, 17.5, -65, 19, -67.5, 19, -67.5, 17.5)},
	)
}

func newCoverage(t *testing.T, polygons ...airspace.Polygon) airspace.Coverage {
	t.Helper()
	coverage, err := airspace.NewCoverage(polygons)
	require.NoError(t, err)
	return coverage
}

// Package airspacetest builds the domain's values for tests.
package airspacetest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
)

// Ring takes each position's longitude, then its latitude.
func Ring(t testing.TB, coordinates ...float64) airspace.LinearRing {
	t.Helper()
	var ring airspace.LinearRing
	for i := 0; i < len(coordinates); i += 2 {
		ring = append(ring, position(t, coordinates[i], coordinates[i+1]))
	}
	return ring
}

func position(t testing.TB, longitude, latitude float64) airspace.Position {
	t.Helper()
	p, err := airspace.NewPosition(airspace.Longitude(longitude), airspace.Latitude(latitude))
	require.NoError(t, err)
	return p
}

// Box takes its edges in GeoJSON's order.
func Box(t testing.TB, west, south, east, north float64) airspace.BoundingBox {
	t.Helper()
	box, err := airspace.NewBoundingBox(position(t, west, south), position(t, east, north))
	require.NoError(t, err)
	return box
}

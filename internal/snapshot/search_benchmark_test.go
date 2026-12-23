package snapshot_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/airspace"
	"bwawan.com/air/internal/airspace/airspacetest"
	"bwawan.com/air/internal/snapshot"
	"bwawan.com/air/internal/snapshot/snapshottest"
)

// The FAA's largest layer, and the most positions of any ring it publishes (air-1md.1).
const (
	facilityMapCells   = 380_999
	coastlinePositions = 93_031
)

const pageSize = 1000

func BenchmarkSearchAtNationalSize(b *testing.B) {
	store, err := snapshot.NewStore(snapshottest.TFRs(b))
	require.NoError(b, err)
	require.NoError(b, store.Swap(b.Context(), "faa-tfr",
		snapshot.New(airspace.NewLoad(time.Now()), nationalAirspaces(b))))

	for name, tc := range map[string]struct {
		box   airspace.BoundingBox
		found int
	}{
		"a point inside the coastline alone": {airspacetest.Box(b, -98.01, 39.01, -98.01, 39.01), 1},
		"one airport":                        {airspacetest.Box(b, -110, 30, -109.6, 30.4), 577},
		"the first page of the country":      {airspacetest.Box(b, -125, 24, -66, 50), pageSize},
		"nothing":                            {airspacetest.Box(b, 0, 0, 1, 1), 0},
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				require.Equal(b, tc.found, countPage(b, store, tc.box))
			}
		})
	}
}

func BenchmarkBuildingASnapshotAtNationalSize(b *testing.B) {
	airspaces := nationalAirspaces(b)
	load := airspace.NewLoad(time.Now())

	for b.Loop() {
		snapshot.New(load, airspaces)
	}
}

func countPage(b *testing.B, store *snapshot.Store, box airspace.BoundingBox) int {
	b.Helper()
	found := 0
	for _, err := range store.Search(b.Context(), snapshot.Query{Source: "faa-tfr", Box: box}) {
		require.NoError(b, err)
		found++
		if found == pageSize {
			break
		}
	}
	return found
}

// nationalAirspaces are cells a minute of arc wide, in a block of 24 by 24 at each airport,
// inside one coastline.
func nationalAirspaces(b *testing.B) []airspace.Airspace {
	b.Helper()
	airspaces := []airspace.Airspace{snapshottest.StadiumTFR(b, "coastline", coastline(b))}
	for i := range facilityMapCells {
		airport, cell := i/(24*24), i%(24*24)
		west := -110 + float64(airport%30) + float64(cell%24)/60
		south := 30 + float64(airport/30)/2 + float64(cell/24)/60
		east, north := west+1.0/60, south+1.0/60
		airspaces = append(airspaces, snapshottest.StadiumTFR(b, fmt.Sprint("cell ", i),
			airspace.Polygon{airspacetest.Ring(b,
				west, south, east, south, east, north, west, north, west, south)}))
	}
	return airspaces
}

func coastline(b *testing.B) airspace.Polygon {
	b.Helper()
	var coordinates []float64
	for i := range coastlinePositions - 1 {
		angle := 2 * math.Pi * float64(i) / (coastlinePositions - 1)
		inlets := 1 + 0.01*math.Sin(500*angle)
		coordinates = append(coordinates,
			-98+30*inlets*math.Cos(angle), 39+15*inlets*math.Sin(angle))
	}
	coordinates = append(coordinates, coordinates[0], coordinates[1])
	return airspace.Polygon{airspacetest.Ring(b, coordinates...)}
}

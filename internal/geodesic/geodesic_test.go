package geodesic_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/geodesic"
)

// About 10 µm on the ground.
const (
	degreesTolerance = 1e-10
	radiansTolerance = 1e-12
	metersTolerance  = 1e-5
)

// The expected values come from Karney's GeographicLib 2.1, which uses other formulae.
func TestTravelsAlongTheEllipsoid(t *testing.T) {
	for name, tc := range map[string]struct {
		from    geodesic.Point
		azimuth float64
		meters  float64
		to      geodesic.Point
		arrival float64
	}{
		"three nautical miles northeast of Washington": {
			geodesic.Point{Longitude: -77.0365, Latitude: 38.8977}, 30, 5556,
			geodesic.Point{Longitude: -77.00445783446254, Latitude: 38.941038242857246},
			30.020129726796544,
		},
		"250 nautical miles southwest of Nome": {
			geodesic.Point{Longitude: -165.25, Latitude: 64.5}, 200, 463_000,
			geodesic.Point{Longitude: -168.13592330443686, Latitude: 60.56439447854814},
			-162.56222092016262,
		},
		"in the southern hemisphere": {
			geodesic.Point{Longitude: -170.7, Latitude: -14.3}, 110, 55_560,
			geodesic.Point{Longitude: -170.21572969698624, Latitude: -14.47125307526572},
			109.87968373494475,
		},
		"2,000 km northeast of Hawaii": {
			geodesic.Point{Longitude: -160, Latitude: 20}, 30, 2_000_000,
			geodesic.Point{Longitude: -149.12472397923102, Latitude: 35.26387418784497},
			35.101103833928896,
		},
	} {
		t.Run(name, func(t *testing.T) {
			to, arrival := geodesic.Travel(tc.from, radians(tc.azimuth), tc.meters)

			require.InDelta(t, tc.to.Longitude, to.Longitude, degreesTolerance)
			require.InDelta(t, tc.to.Latitude, to.Latitude, degreesTolerance)
			require.InDelta(t, radians(tc.arrival), arrival, radiansTolerance)
		})
	}
}

func TestRejectsPointsOverAQuarterOfTheGlobeApart(t *testing.T) {
	cairo := geodesic.Point{Longitude: 31, Latitude: 30}

	_, _, err := geodesic.Between(cairo, geodesic.Point{Longitude: 140, Latitude: 30})
	require.NoError(t, err)

	_, _, err = geodesic.Between(cairo, geodesic.Point{Longitude: 141, Latitude: 30})
	require.EqualError(t, err, "points are over a quarter of the globe apart")
}

// The point lies where TestTravelsAlongTheEllipsoid ends.
func TestRunsClockwiseRoundACircle(t *testing.T) {
	washington := geodesic.Point{Longitude: -77.0365, Latitude: 38.8977}

	at, azimuth := geodesic.OnCircle(washington, 5556, radians(30))

	require.InDelta(t, -77.00445783446254, at.Longitude, degreesTolerance)
	require.InDelta(t, 38.941038242857246, at.Latitude, degreesTolerance)
	require.InDelta(t, radians(120.020129726796544), azimuth, radiansTolerance)
}

func TestPointsAnAzimuthOnAPlaneOfDegrees(t *testing.T) {
	nome := geodesic.Point{Longitude: -165.25, Latitude: 64.5}
	const azimuth = 0.7
	ahead, _ := geodesic.Travel(nome, azimuth, 10)
	behind, _ := geodesic.Travel(nome, azimuth, -10)

	east, north := nome.Direction(azimuth)

	require.InDelta(t,
		(ahead.Longitude-behind.Longitude)/(ahead.Latitude-behind.Latitude), east/north, 1e-8)
	require.Positive(t, north)
}

func radians(degrees float64) float64 { return degrees * math.Pi / 180 }

func TestMeasuresTheGeodesicBetweenTwoPoints(t *testing.T) {
	for name, tc := range map[string]struct {
		from, to geodesic.Point
		azimuth  float64
		meters   float64
	}{
		"an edge of a TFR on Guam": {
			geodesic.Point{Longitude: 145.13527778, Latitude: 13.64166667},
			geodesic.Point{Longitude: 144.74694444, Latitude: 13.47666667},
			-113.43010889663383, 45_824.892727159924,
		},
		"Anchorage to Cold Bay": {
			geodesic.Point{Longitude: -149.9, Latitude: 61.2},
			geodesic.Point{Longitude: -162.7, Latitude: 55.3},
			-125.57756761232244, 995_322.7781356288,
		},
		"a quarter of the globe, from the equator to the pole": {
			geodesic.Point{Longitude: -90, Latitude: 0},
			geodesic.Point{Longitude: -90, Latitude: 90},
			0, 10_001_965.729312724,
		},
		"a point to itself": {
			geodesic.Point{Longitude: -149.9, Latitude: 61.2},
			geodesic.Point{Longitude: -149.9, Latitude: 61.2},
			0, 0,
		},
		"across the antimeridian, the short way round": {
			geodesic.Point{Longitude: 179.9, Latitude: 51.9},
			geodesic.Point{Longitude: -179.3, Latitude: 52.4},
			44.22978776617412, 78_061.66165164951,
		},
	} {
		t.Run(name, func(t *testing.T) {
			azimuth, meters, err := geodesic.Between(tc.from, tc.to)

			require.NoError(t, err)
			require.InDelta(t, radians(tc.azimuth), azimuth, radiansTolerance)
			require.InDelta(t, tc.meters, meters, metersTolerance)
		})
	}
}

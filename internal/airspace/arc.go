package airspace

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/peterstace/simplefeatures/geom"

	"bwawan.com/air/internal/geodesic"
)

// arc sweeps clockwise round its center, from an azimuth. Its angles are in radians.
type arc struct {
	center         geodesic.Point
	radiusMeters   float64
	azimuth, sweep float64
}

func (a arc) curve() curve {
	segments := a.segments()
	points := make(curve, segments+1)
	for i := range points {
		fromCenter := a.azimuth + a.sweep*float64(i)/float64(segments)
		points[i] = newCurvePoint(geodesic.OnCircle(a.center, a.radiusMeters, fromCenter))
	}
	return points
}

func (a arc) segments() int {
	return segmentCount(a.radiusMeters*a.sweep, 1/a.radiusMeters, a.highestLatitude())
}

func (a arc) highestLatitude() float64 { return highestLatitude(a.center.Latitude, a.radiusMeters) }

// maxRadiusMiss is the most by which an arc's published radius may differ from the distance to
// either end, along with a tenth of the radius. The FAA's TFRs reached 0.09 NM on 2026-12-23.
const maxRadiusMiss NauticalMiles = 0.25

// arcEdge joins two corners of a ring by an arc at its published radius (R33). The corners
// seldom lie on it, so a straight line toward or away from its center joins each to it.
type arcEdge struct {
	from, to             geodesic.Point
	fromMeters, toMeters float64 // from the center
	arc                  arc     // clockwise, whichever way the edge runs
	runsCounterclockwise bool
}

func newArcEdge(from, to geodesic.Point, published publishedArc) (arcEdge, error) {
	if err := published.radius.checkRange(); err != nil {
		return arcEdge{}, err
	}

	center := unwrapped(published.center.point(), from)
	fromAzimuth, fromMeters, fromErr := geodesic.Between(center, from)
	toAzimuth, toMeters, toErr := geodesic.Between(center, to)
	if err := cmp.Or(fromErr, toErr); err != nil {
		return arcEdge{}, err
	}
	if err := published.radius.checkMisses(fromMeters, toMeters); err != nil {
		return arcEdge{}, err
	}

	radiusMeters := published.radius.meters()
	if math.Round(math.Remainder(toAzimuth-fromAzimuth, 2*math.Pi)*radiusMeters) == 0 {
		return arcEdge{}, errors.New("could be no arc or a whole circle: " +
			"its ends lie within 0.5 m of one direction from its center")
	}

	start, end := fromAzimuth, toAzimuth
	if !published.isClockwise {
		start, end = toAzimuth, fromAzimuth
	}
	edge := arcEdge{
		from: from, to: to, fromMeters: fromMeters, toMeters: toMeters,
		arc: arc{
			center: center, radiusMeters: radiusMeters,
			azimuth: start, sweep: math.Mod(end-start+2*math.Pi, 2*math.Pi),
		},
		runsCounterclockwise: !published.isClockwise,
	}
	return edge, checkLatitude(edge.arc.highestLatitude())
}

func (r NauticalMiles) checkMisses(fromMeters, toMeters float64) error {
	missedMeters := max(math.Abs(fromMeters-r.meters()), math.Abs(toMeters-r.meters()))
	missed := NauticalMiles(missedMeters / metersPerNauticalMile).toThousandth()
	if most := min(maxRadiusMiss, r/10).toThousandth(); missed > most {
		return fmt.Errorf("radius of %v NM misses an end by %v NM, over the maximum of %v NM",
			r, missed, most)
	}
	return nil
}

func (r NauticalMiles) toThousandth() NauticalMiles {
	return NauticalMiles(math.Round(float64(r)*1000) / 1000)
}

func (e arcEdge) segments() int { return e.arc.segments() }

func (e arcEdge) path(alongside func(curve) []geom.XY) []geom.XY {
	curve := e.arc.curve()
	if e.runsCounterclockwise {
		slices.Reverse(curve)
	}
	path := append([]geom.XY{toXY(e.from)}, alongside(curve)...)
	return append(path, toXY(e.to))
}

// throughCorners runs near the arc, its distance from the center changing evenly between them.
func (e arcEdge) throughCorners() []geom.XY {
	segments := e.segments()
	path := make([]geom.XY, segments+1)
	azimuth, turn := e.arc.azimuth, e.arc.sweep
	if e.runsCounterclockwise {
		azimuth, turn = azimuth+turn, -turn
	}
	for i := range path {
		share := float64(i) / float64(segments)
		meters := e.fromMeters + share*(e.toMeters-e.fromMeters)
		at, _ := geodesic.Travel(e.arc.center, azimuth+share*turn, meters)
		path[i] = toXY(at)
	}
	path[0], path[segments] = toXY(e.from), toXY(e.to) // corners stay exact
	return path
}

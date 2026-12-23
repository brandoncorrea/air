package airspace

import (
	"cmp"
	"errors"
	"fmt"
	"math"

	"github.com/peterstace/simplefeatures/geom"
)

// minPositionsPerRing is a triangle's three corners and its first again (RFC 7946 §3.1.6).
const minPositionsPerRing = 4

// minMeanRingWidthDegrees tells a flat ring from a sliver. A flat ring measures up to about
// 6e-14° wide once its coordinates round to float64s, and the FAA's narrowest sliver 8.5e-9°.
const minMeanRingWidthDegrees = 1e-12

// About twice the largest in the FAA's ArcGIS layers (air-1md.1).
const (
	defaultPositionsPerRing = 200_000
	defaultRingsPerPolygon  = 100
	defaultPolygons         = 20
)

// BoundarySizeLimits cap the lateral boundary a source can send, since checking one costs
// time and memory. A zero field means its default.
type BoundarySizeLimits struct {
	PositionsPerRing int // 200,000 by default
	RingsPerPolygon  int // 100 by default
	Polygons         int // 20 by default
}

// LinearRing is a closed run of positions, its last the same as its first.
type LinearRing []Position

// Polygon is its exterior ring, then its holes.
type Polygon []LinearRing

// LateralBoundary is an airspace's horizontal edge, made of one polygon or more, always with
// a well-defined inside.
type LateralBoundary struct {
	polygons geom.MultiPolygon
}

func NewLateralBoundary(
	polygons []Polygon, limits BoundarySizeLimits,
) (LateralBoundary, error) {
	if err := limits.orDefaults().check(polygons); err != nil {
		return LateralBoundary{}, err
	}

	multiPolygon := toMultiPolygon(polygons)
	if err := checkInside(multiPolygon); err != nil {
		return LateralBoundary{}, err
	}
	if err := checkAreas(multiPolygon); err != nil {
		return LateralBoundary{}, err
	}
	return LateralBoundary{polygons: multiPolygon.ForceCCW()}, nil
}

// Polygons follow the right-hand rule, whichever way they were given: exterior rings run
// counterclockwise, and holes clockwise (RFC 7946 §3.1.6).
func (b LateralBoundary) Polygons() []Polygon {
	return fromMultiPolygon(b.polygons)
}

// WKB is the boundary in OGC's well-known binary, which keeps every coordinate exactly.
func (b LateralBoundary) WKB() []byte { return b.polygons.AsBinary() }

// LateralBoundaryFromWKB reads back what WKB wrote. It doesn't check the boundary's inside
// again, which costs too much to do on each read, so never give it a source's data.
func LateralBoundaryFromWKB(wkb []byte) (LateralBoundary, error) {
	geometry, err := geom.UnmarshalWKB(wkb, geom.NoValidate{})
	if err != nil {
		return LateralBoundary{}, fmt.Errorf("read a lateral boundary from WKB: %w", err)
	}
	polygons, isMultiPolygon := geometry.AsMultiPolygon()
	if !isMultiPolygon {
		return LateralBoundary{}, fmt.Errorf(
			"read a lateral boundary from WKB: it holds a %s", geometry.Type())
	}
	return LateralBoundary{polygons: polygons}, nil
}

func (b LateralBoundary) isUnset() bool { return b.polygons.IsEmpty() }

func (l BoundarySizeLimits) orDefaults() BoundarySizeLimits {
	return BoundarySizeLimits{
		PositionsPerRing: cmp.Or(l.PositionsPerRing, defaultPositionsPerRing),
		RingsPerPolygon:  cmp.Or(l.RingsPerPolygon, defaultRingsPerPolygon),
		Polygons:         cmp.Or(l.Polygons, defaultPolygons),
	}
}

// check finds what needs no geometry, so that nothing oversized reaches the costlier checks.
func (l BoundarySizeLimits) check(polygons []Polygon) error {
	if len(polygons) == 0 {
		return errors.New("lateral boundary has no polygons")
	}
	if len(polygons) > l.Polygons {
		return fmt.Errorf("lateral boundary has %d polygons, over the size limit of %d",
			len(polygons), l.Polygons)
	}

	var problems []error
	for i, polygon := range polygons {
		for _, problem := range l.problemsInPolygon(polygon) {
			problems = append(problems, fmt.Errorf("polygon at index %d: %w", i, problem))
		}
	}
	return errors.Join(problems...)
}

// checkSegments finds a ring too large before any of its curves are cut.
func (l BoundarySizeLimits) checkSegments(segments int) error {
	if most := l.orDefaults().PositionsPerRing; segments > most {
		return fmt.Errorf(
			"cuts into %d segments, over the size limit of %d positions", segments, most)
	}
	return nil
}

func (l BoundarySizeLimits) problemsInPolygon(polygon Polygon) []error {
	if len(polygon) == 0 {
		return []error{errors.New("has no rings")}
	}
	if len(polygon) > l.RingsPerPolygon {
		return []error{
			fmt.Errorf("has %d rings, over the size limit of %d", len(polygon), l.RingsPerPolygon),
		}
	}

	var problems []error
	for i, ring := range polygon {
		for _, problem := range l.problemsInRing(ring) {
			problems = append(problems, fmt.Errorf("ring at index %d: %w", i, problem))
		}
	}
	return problems
}

func (l BoundarySizeLimits) problemsInRing(ring LinearRing) []error {
	if len(ring) < minPositionsPerRing {
		return []error{
			fmt.Errorf("has %d positions, fewer than %d", len(ring), minPositionsPerRing),
		}
	}
	if len(ring) > l.PositionsPerRing {
		return []error{
			fmt.Errorf("has %d positions, over the size limit of %d", len(ring), l.PositionsPerRing),
		}
	}

	var problems []error
	if first, last := ring[0], ring[len(ring)-1]; first != last {
		problems = append(problems,
			fmt.Errorf("isn't closed: it starts at %v and ends at %v", first, last))
	}
	if err := checkLongitudeSpans(ring); err != nil {
		problems = append(problems, err)
	}
	return problems
}

// checkLongitudeSpans rejects an edge that could go either way round the earth. It names
// only the first, since a ring can have as many as it has positions.
func checkLongitudeSpans(ring LinearRing) error {
	for i, to := range ring[1:] {
		from := ring[i]
		if math.Abs(float64(to.longitude-from.longitude)) > 180 {
			return fmt.Errorf(
				"its edge from %v to %v spans more than 180° of longitude", from, to)
		}
	}
	return nil
}

func checkInside(multiPolygon geom.MultiPolygon) error {
	if err := multiPolygon.Validate(); err != nil {
		return fmt.Errorf("lateral boundary has no well-defined inside: %w", err)
	}
	return nil
}

// checkAreas finds the flat rings that rounding left simple, which Validate accepts.
func checkAreas(multiPolygon geom.MultiPolygon) error {
	var problems []error
	for i := range multiPolygon.NumPolygons() {
		for j, ring := range multiPolygon.PolygonN(i).DumpRings() {
			if meanWidth(ring) < minMeanRingWidthDegrees {
				problems = append(problems, fmt.Errorf(
					"polygon at index %d: ring at index %d: has no area: it averages under %v° wide",
					i, j, minMeanRingWidthDegrees))
			}
		}
	}
	return errors.Join(problems...)
}

// meanWidth is twice the ring's area over its perimeter, as for a long thin rectangle.
func meanWidth(ring geom.LineString) float64 {
	area := geom.NewPolygon([]geom.LineString{ring}).Area()
	return 2 * area / ring.Length()
}

func toMultiPolygon(polygons []Polygon) geom.MultiPolygon {
	converted := make([]geom.Polygon, len(polygons))
	for i, polygon := range polygons {
		rings := make([]geom.LineString, len(polygon))
		for j, ring := range polygon {
			rings[j] = toLineString(ring)
		}
		converted[i] = geom.NewPolygon(rings)
	}
	return geom.NewMultiPolygon(converted)
}

func toLineString(ring LinearRing) geom.LineString {
	var coordinates []float64
	for _, position := range ring {
		coordinates = append(coordinates,
			float64(position.longitude), float64(position.latitude))
	}
	return geom.NewLineString(geom.NewSequence(coordinates, geom.DimXY))
}

func fromMultiPolygon(multiPolygon geom.MultiPolygon) []Polygon {
	polygons := make([]Polygon, multiPolygon.NumPolygons())
	for i := range polygons {
		for _, ring := range multiPolygon.PolygonN(i).DumpRings() {
			polygons[i] = append(polygons[i], fromLineString(ring))
		}
	}
	return polygons
}

func fromLineString(ring geom.LineString) LinearRing {
	coordinates := ring.Coordinates()
	positions := make(LinearRing, coordinates.Length())
	for i := range positions {
		positions[i] = fromXY(coordinates.GetXY(i))
	}
	return positions
}

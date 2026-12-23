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

// Edge runs from its own corner of a ring to the next edge's.
type Edge struct {
	from Position
	arc  *publishedArc // nil for a great circle
}

// GreatCircleFrom takes the shortest way to the next corner, on the WGS 84 ellipsoid.
func GreatCircleFrom(from Position) Edge {
	return Edge{from: from}
}

// ClockwiseArcFrom runs clockwise round a center to the next corner.
func ClockwiseArcFrom(from, center Position, radius NauticalMiles) Edge {
	return Edge{from: from, arc: &publishedArc{center: center, radius: radius, isClockwise: true}}
}

// CounterclockwiseArcFrom runs counterclockwise round a center to the next corner.
func CounterclockwiseArcFrom(from, center Position, radius NauticalMiles) Edge {
	return Edge{from: from, arc: &publishedArc{center: center, radius: radius}}
}

type publishedArc struct {
	center      Position
	radius      NauticalMiles
	isClockwise bool
}

// CurvedRing is the edge of an area without holes, as a source publishes it. Its last edge
// ends where its first starts.
type CurvedRing struct {
	sides  []side
	limits BoundarySizeLimits
}

type side interface {
	segments() int
	path(alongside func(curve) []geom.XY) []geom.XY
	throughCorners() []geom.XY
}

func NewCurvedRing(edges []Edge, limits BoundarySizeLimits) (CurvedRing, error) {
	if len(edges) < 2 {
		return CurvedRing{}, fmt.Errorf("ring has %d edges, fewer than 2", len(edges))
	}

	ring := CurvedRing{limits: limits}
	start := edges[0].from.point()
	from := start
	for i, edge := range edges {
		to := unwrapped(edges[(i+1)%len(edges)].from.point(), from)
		if err := ring.add(from, to, edge.arc); err != nil {
			return CurvedRing{}, fmt.Errorf("edge at index %d: %w", i, err)
		}
		from = to
	}

	if from != start {
		return CurvedRing{}, errors.New("ring goes round a pole")
	}
	if err := limits.checkSegments(ring.segments()); err != nil {
		return CurvedRing{}, err
	}
	return ring, nil
}

func (r *CurvedRing) add(from, to geodesic.Point, arc *publishedArc) error {
	if from == to {
		return fmt.Errorf("starts and ends at [%v, %v]", to.Longitude, to.Latitude)
	}

	if arc == nil {
		edge, err := newGreatCircle(from, to)
		r.sides = append(r.sides, edge)
		return err
	}
	edge, err := newArcEdge(from, to, *arc)
	r.sides = append(r.sides, edge)
	return err
}

func (r CurvedRing) segments() int {
	var segments int
	for _, side := range r.sides {
		segments += side.segments()
	}
	return segments
}

// Grown holds all of the area, for one that limits flight. It reaches at most 0.5 m past it.
// Where an edge crosses the arc that it meets at a corner, it holds the loop between them too.
// It leaves out a corner past the arc where the ring folds flat, as a spike has no area.
func (r CurvedRing) Grown() (LateralBoundary, error) {
	outside, inside, err := r.outlines()
	if err != nil {
		return LateralBoundary{}, err
	}
	area, areaErr := withoutLoops(outside)
	loops, loopsErr := loopsOf(inside) // which runs outside a loop, as that winds the other way
	if err := cmp.Or(areaErr, loopsErr); err != nil {
		return LateralBoundary{}, err
	}
	for _, loop := range loops {
		if area, err = geom.Union(area, loop.AsGeometry()); err != nil {
			return LateralBoundary{}, fmt.Errorf("add a loop at a corner: %w", err)
		}
	}
	return boundaryOf(area, r.limits)
}

// Inscribed lies within the area, for a part subtracted from one that limits flight. It falls
// at most 0.5 m short of it, and leaves out the loops that Grown holds.
func (r CurvedRing) Inscribed() (LateralBoundary, error) {
	_, inside, err := r.outlines()
	if err != nil {
		return LateralBoundary{}, err
	}
	area, err := withoutLoops(inside)
	if err != nil {
		return LateralBoundary{}, err
	}
	return boundaryOf(area, r.limits)
}

func (r CurvedRing) outlines() (outside, inside geom.Polygon, err error) {
	throughCorners := polygonWithin(r.throughCorners())
	if err := checkInside(throughCorners.AsMultiPolygon()); err != nil {
		return geom.Polygon{}, geom.Polygon{}, err
	}

	left, right := polygonWithin(r.path(curve.keepingLeft)), polygonWithin(r.path(curve.keepingRight))
	if throughCorners.IsCCW() {
		return right, left, nil
	}
	return left, right, nil
}

// withoutLoops keeps what a polygon's ring winds round the way it winds round the whole.
func withoutLoops(polygon geom.Polygon) (geom.Geometry, error) {
	if polygon.Validate() == nil {
		return polygon.AsGeometry(), nil
	}
	simple, err := geom.Buffer(polygon.AsGeometry(), 0)
	if err != nil {
		return geom.Geometry{}, fmt.Errorf("leave out loops at corners: %w", err)
	}
	return simple, nil
}

// loopsOf finds what a polygon's ring winds round against the way it winds round the whole.
// A buffer keeps what its polygons wind round more than zero times, so with a box round the
// ring, that is all but the loops.
func loopsOf(polygon geom.Polygon) ([]geom.Polygon, error) {
	if polygon.Validate() == nil {
		return nil, nil
	}
	box := polygon.Envelope().AsGeometry()
	boxed := geom.NewMultiPolygon(append(polygonsIn(box), polygon))
	allButLoops, err := geom.Buffer(boxed.AsGeometry(), 0)
	if err != nil {
		return nil, fmt.Errorf("find loops at corners: %w", err)
	}
	loops, err := geom.Difference(box, allButLoops)
	if err != nil {
		return nil, fmt.Errorf("find loops at corners: %w", err)
	}
	return slices.DeleteFunc(polygonsIn(loops), isFold), nil
}

// foldWidthDegrees is about 1 cm.
const foldWidthDegrees = 1e-7

// isFold finds the slivers where an edge runs back along the line from its corner to the arc.
func isFold(loop geom.Polygon) bool {
	return math.Round(meanWidth(loop.ExteriorRing())/foldWidthDegrees) == 0
}

func (r CurvedRing) throughCorners() []geom.XY {
	return r.joined(side.throughCorners)
}

func (r CurvedRing) path(alongside func(curve) []geom.XY) []geom.XY {
	return r.joined(func(s side) []geom.XY { return s.path(alongside) })
}

func (r CurvedRing) joined(pathOf func(side) []geom.XY) []geom.XY {
	var path []geom.XY
	for _, side := range r.sides {
		points := pathOf(side)
		path = append(path, points[:len(points)-1]...) // its end starts the next side
	}
	return append(path, path[0])
}

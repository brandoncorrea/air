# air-d1x.2 — Model positions and bounding boxes

## D1. Longitude and latitude are separate Go types

No range check catches a swapped pair across the eastern US, so `NewPosition` takes a
`Longitude` and a `Latitude`, and the compiler refuses one for the other. Order is decided
once, where an adapter converts its raw numbers, and a test of that adapter's exact
coordinates is still the only check there. Weighed: two `float64` parameters, which any
caller can swap unseen.

## D2. A bounding box is built from two positions

`NewBoundingBox` takes the southwest and northeast corners, RFC 7946 §5's own order, so the
range checks have one home and a box can't hold an unchecked number.

## D3. Boxes that only touch intersect, and -180° and 180° are one meridian

Changes what a client is told about airspace: a search whose edge or corner only touches an
airspace's box finds it, and one ending at 180° touches one starting at -180°. Missing an
airspace is the unsafe error, and air-lny.2 asks for a touching edge. PostGIS compares plain
coordinates, so on SRID 4326 it holds -180° and 180° apart: air-lny.2's contract suite needs
this case for both stores to agree.

The poles stay an exception: every longitude at ±90° is one point, yet boxes that reach a pole
at different longitudes don't meet there, because boxes and the edges they bound are planar
(RFC 7946 §3.1.1), and PostGIS would answer the same.

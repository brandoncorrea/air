# air-d1x.3 — Validate lateral boundaries

## D1. The type admits only polygons, so there is no GeoJSON type to check here

`NewLateralBoundary` takes polygons, one or more, and nothing else compiles. The `type`
member is GeoJSON's, which the domain knows nothing about, so air-szq.2 rejects a `Point` or
a `GeometryCollection` by name. A `Polygon` and a `MultiPolygon` of one polygon are the same
boundary, and which one a source sent isn't kept.

## D2. A boundary without polygons, or a polygon without rings, is rejected

simplefeatures calls both valid. An airspace that encloses nothing would never be found, so
it would read as no airspace.

## D3. A ring that touches itself is rejected, not repaired

Changes what a client is told about airspace: the bead asks for this, while air-1md.1's
ruling 9, which the owner hasn't confirmed, would split such a ring at the point. In the
FAA's security layer, 13 of 2,295 records fail on it. What a load does with a record it
can't accept is the source beads' to decide.

## D4. Polygons that overlap, or share an edge, are rejected

Changes what a client is told about airspace. The bead doesn't name it, but
`MultiPolygon.Validate` checks it with the rest, and PostGIS holds such a geometry invalid
too, so its answers about one can't be relied on. No record in the security layer fails on it.

## D5. A ring averaging under 1e-12° wide has no area

A flat ring overlaps itself, so `Validate` rejects it, but only while its positions stay in
line. Rounding decimal degrees to float64s moves them, and a flat ring then passes with a
winding that is noise. So the ring's mean width, twice its area over its perimeter, has a
minimum: 1e-12° is about 0.1 µm. Of 240,000 random flat rings, the widest measured 5.9e-14°,
most of it rounding in the area itself. The narrowest ring in the FAA's security and special
use layers is 8.5e-9°, by the reviewer's measure.

A minimum area can't tell them apart, since a long flat ring has more area than a short
sliver. The security layer has rings of under 10 cm², and they pass: they have an inside, and
rejecting the slivers cut out of two Pearl Harbor records would lose both records. air-1md.1
counted 6 records with a "zero-area" ring. They match the 6 whose smallest ring is under
1.1e-13 square degrees, not zero. Rounded to six decimals some would collapse, which is
air-szq.1's to handle.

## D6. A size limit bounds memory, not the worst case's time

The security layer's largest boundary, 93,493 positions, takes about 50 ms, and all 2,295
take 0.5 s. A ring built so that every edge's box overlaps every other's costs the square of
its positions: 20,000 take 5 s, so 200,000 would take minutes. Nothing in that layer comes
near it, and a stuck load leaves the last snapshot to go stale, which answers `503`. Weighed:
a lower cap, which would reject the coastal waters.

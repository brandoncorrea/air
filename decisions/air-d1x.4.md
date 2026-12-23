# air-d1x.4 — Densify circles, arcs and great-circle edges on the safe side

## D1. The true curve is the one on the WGS 84 ellipsoid

A circle is every point at the radius along the ellipsoid, and a great-circle edge is a
geodesic. A sphere puts a 30 NM circle up to about 280 m off. `internal/geodesic` is
Vincenty's formulae, written here because a geodesic library would be a dependency the bead
doesn't name. It agrees with GeographicLib to about 10 µm.

## D2. A curve strays at most 0.5 m

Circles, arcs and great-circle edges alike. That is well inside the arc second, about 30 m, to
which most TFRs give a position. It costs 746 positions for a 30 NM circle. Weighed: 10 m,
which needs under a quarter as many.

## D3. The caller names the area's side, not each curve's

`Grown` and `Inscribed` apply to a whole circle or ring. The ring's winding then says which
side of each edge the area lies on, so a concave arc in a grown area comes out inscribed and
no caller has to work it out.

## D4. An arc runs at its published radius

Changes what a client is told about airspace. A source gives an arc's radius and both its
ends, and they seldom agree: FDC 6/4143's ends lie 0.09 NM outside its 15.3 NM radius. The
owner ruled that the published radius holds, and that the boundary still passes through the
published corners (R33). What R33 leaves open:

- **How a corner meets its arc:** by a straight line toward or away from the arc's center. The
  arc then starts and stops in the directions the source gives.
- **An edge that crosses its own arc near their corner** leaves a loop between the crossing and
  the corner. Where it's unclear whether that is in the area, a grown area holds it and an
  inscribed one leaves it out. In the FAA's TFRs of 2026-12-23 the largest covers 83 m².
- **An edge that runs back along that line,** as a pie slice's does, folds it flat. A loop
  averaging under about 5 mm wide is such a fold and is left out. A corner past the arc then
  lies outside even a grown area, the one exception to R33's "passes through the published
  corners": a spike without width has no area, and a valid ring can't have one. FDC 6/4116's
  two corners do, 13.1 m and 12.4 m past its arc.

## D5. What can't be densified safely is rejected

Changes what a client is told about airspace, since a source's loader must then decide what to
do with the record. All 52 shapes in the FAA's TFRs of 2026-12-23 pass.

- A radius outside 0.01 to 250 NM, or one that misses an end by over 0.25 NM or a tenth of itself.
- A curve that could pass 85° of latitude, a ring round a pole, and an edge across the
  equator, where a geodesic's bend changes sides.
- An edge over a quarter of the globe long, and a ring over 360° of longitude wide.
- An arc whose ends lie within 0.5 m of one direction from its center, which could be all or
  nothing.

## D6. Taking one boundary from another is left to air-1md.9

This bead's criteria ask for a subtracted part to be inscribed, which `Inscribed` does. The
subtraction itself is among air-1md.9's criteria ("built from its parts and operators").

## D7. Rounding when writing GeoJSON isn't allowed for here

The area touches the true curve. Rounded to six decimals, the 52 shapes let the true curve out by
up to 6 cm. Straight boundaries round the same way, so the margin, if one is wanted, belongs
to the encoder (air-szq.1).

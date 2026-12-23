# air-d1x.10 — Subtract one lateral boundary from another

## D1. Rounding may move an edge either way, usually by a few nanometers

Changes what a client is told about airspace, by far less than the 6 cm that GeoJSON's six
decimals do (air-d1x.4 D7). An area can so shrink by that much, where the rule is that it only
grows.

- **Shapes from published coordinates, and densified circles:** at most 6e-14°, 7 nm.
- **Shapes built to run within a hair of each other:** at most 9e-10°, 0.1 mm, in 1.7 million
  tries. There simplefeatures' overlay snaps corners together, and can widen its tolerance as it
  retries. Its last would be 0.2 m, and it doesn't say which it used, so this is what was seen and
  not a bound.

Weighed: shrinking the part by a margin first, so that rounding could only grow the area. It would
leave a strip as wide as the margin along every edge the two share, and move every cut.

## D2. Corners and edges within about 5e-13° of each other are the same

A corner published on a slanted edge lies a hair off it once rounded to float64s. An overlay of the
two left needles along the edge in 38% of cuts, and sometimes gave a wrong answer. Before one:

- A corner of the part moves onto the area's corner that it lies on but for rounding. An earlier
  part's cut calculates a corner, and the next part may publish one there.
- Each shape's edge takes in the other's corners that lie along it.

Either moves an edge by at most that hair, 0.06 µm.

Weighed: removing the needles afterwards. It would leave narrow necks and the wrong answers.

## D3. What can't be subtracted safely is an error

A source's loader must then decide what to do with the record.

- **The part covers the whole area.**
- **A shape folds back along the edge the two share,** so that it overlaps itself once aligned.
  The overlay answered such shapes wrongly, by up to 1.3 square degrees, with no error.
- **The two sides don't add up to the whole area,** within 5e-12° averaged along its edge. An
  average can miss an error on a short edge, and one that both sides share.
- **A remaining piece averages under 1e-12° wide,** which no lateral boundary's ring may.
- **The result is over a size limit.** Where a grown area and an inscribed part share an arc, their
  densified edges cross at every segment and leave slivers up to 1 m wide, over 100 of them for a
  whole circle. The default limit is 20 polygons.

The middle three met none of 137,000 parts on published decimals that didn't fold back, many with
corners where an earlier part cut.

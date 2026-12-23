# Airspace Data

A rule that cites a section (§) comes from RFC 7946. The rest are this project's.

## Unknown Is Never Empty

A client plans a flight on an empty FeatureCollection.

- **Answer `503` when the service can't vouch for an answer:** a source it depends on is
  stale or has never loaded, or the store can't be read.
- **Never answer a query outside the data's coverage as if it were empty.** Reject it,
  or state in the answer what coverage it reflects.
- **State how current every answer is:** each source's edition or effective date, and
  when we loaded it.
- **Never fall back to empty on an error path.** A failed search that returns
  `nil, nil` is this bug.

## Coordinates

- **A GeoJSON position is `[longitude, latitude]`** in decimal degrees on WGS 84
  (§3.1.1, §4). Sources may write a position latitude first (AIXM's GML on EPSG:4326), as
  named fields, or in degrees, minutes and seconds; convert each form in one named function.
- **Take FAA coordinates as WGS 84,** as the US AIP declares them (GEN 2.1), even from a
  dataset that names NAD 83. Don't convert the datum.
- **Range checks miss a swapped pair** whenever both values lie within ±90°, as they do
  across the eastern US. Only a test of the exact coordinates catches it.
- **Longitude lies within ±180° and latitude within ±90°,** inclusive. Out of range is
  rejected, never wrapped or clamped.
- **Reject a `crs` member.** RFC 7946 removed it (Appendix B), and a sender that writes
  one may hold coordinates in another order or unit. An adapter for a source known to
  write one checks its value instead.
- **Reject a third coordinate in an airspace's geometry.** Its vertical extent lives in
  its vertical limits, and a z value would be a second answer. Reject a position longer
  than three elements anywhere; its meaning is unspecified (§3.1.1).
- **Write at most a named number of decimal places.** Six is about 10 cm (§11.2). The
  number of digits we read carries no meaning (§3.1.10).

## Geometry

- **An airspace's geometry is a `Polygon` or a `MultiPolygon`.** Reject any other
  GeoJSON type for it, `GeometryCollection` included.
- **A linear ring has four or more positions, and its first and last are identical**
  (§3.1.6). A polygon's first ring is its exterior; the rest are holes.
- **Accept either winding order, and write the right-hand rule:** exterior rings
  counterclockwise, holes clockwise (§3.1.6). The RFC asks parsers not to reject the
  other order.
- **Rings are simple, have area, and holes lie inside their exterior.** RFC 7946
  doesn't require it, but a self-intersecting ring has no well-defined inside.
- **Cut geometry that crosses the antimeridian** in two when writing it (§3.1.9). Reject
  input with an edge spanning more than 180° of longitude; which way it goes is ambiguous.
- **A bounding box is `[west, south, east, north]`** (§5). West greater than east
  crosses the antimeridian (§5.2); south greater than north is rejected.
- **GeoJSON has no circles, arcs or great-circle edges.** Densify each within a named
  maximum deviation, on the safe side: an area that limits flight may grow, never shrink.
  `airspace.Circle` and `airspace.CurvedRing` do it.
- **Store lateral boundaries as PostGIS `geometry` on SRID 4326, never `geography`,**
  whose great-circle edges disagree with GeoJSON's straight ones (§3.1.1).

## Vertical Limits

- **A vertical limit is a value, a unit and a reference, together.** Never pass a bare
  number. The references are mean sea level, ground level, and the standard pressure
  datum of flight levels.
- **A floor and its ceiling may use different references.** "700 ft AGL up to 18,000 ft
  MSL" is ordinary; keep each as the source published it.
- **The surface and "unlimited" are explicit values,** never zero or a large number,
  whatever sentinel the source uses.
- **Compare and convert only through named conversions.** Feet to meters is exact
  (0.3048). AGL and MSL convert only with terrain data, and a flight level has no fixed
  geometric height. A conversion that lacks the data it needs fails rather than guesses.
- **Approximate on the safe side, and say by how much:** for an area that limits flight,
  a converted floor moves down and a converted ceiling moves up, by the conversion's
  stated error.
- **Convert in the domain, before encoding,** and only where a consumer requires another
  reference or unit. An encoder never converts.

## Time

- **Hold instants as UTC `time.Time`,** and write them in RFC 3339.
- **A recurring schedule keeps its IANA time zone** and is evaluated per instant. Never
  expand it into UTC with a fixed offset; daylight saving time breaks that twice a year.
- **"Until further notice" is an explicit value,** never a zero time or a far-future date.
- **An effective window includes its start and excludes its end.**

## Provenance and Freshness

- **Every airspace carries its provenance:** its source, the source's identifier for
  it, the edition or effective date, and when we loaded it.
- **Every source has a named maximum age,** set by how often it changes. A 28-day NASR
  edition and a TFR feed need different ones; at it, the source's data is stale.
  Configuration may shorten a maximum age, never lengthen it.
- **No cache outlives the data.** `Cache-Control` and internal caches expire no later
  than the data could change, and a TFR can change at any minute.

## Reading GeoJSON

- **Decode with `encoding/json/v2`'s defaults:** member names match case-sensitively,
  and duplicate names and invalid UTF-8 are rejected.
- **Require `type`, and check it names the object expected.** A member the GeoJSON type
  forbids, like `coordinates` on a `Feature` (§7.1), is rejected, not ignored.
- **Ignore other unknown members, and never store them.**

## Writing GeoJSON

- **Serve `application/geo+json`** (§12).
- **Write every object from a typed struct.** A `FeatureCollection`'s `features` is an
  array, never `null` (§3.3).
- **Give each feature an `id`** (§3.2), and carry its vertical limits, schedule and
  provenance in its properties.
- **Write foreign members only where an adopted specification defines them** (§6.1).
- **Never change what a GeoJSON member means** (§7.1), and never write a `crs` member.

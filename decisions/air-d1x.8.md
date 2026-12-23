# air-d1x.8 — Track each source's freshness and coverage

## D1. Data is stale at its maximum age, not only past it

Changes what a client is told about airspace, by an instant: the bead says stale is exact at
maximum age, while the glossary said "older than". At the maximum age itself, or the end of an
edition's cycle, the data is stale, so the answer is an error. An edition's cycle ends when
the next takes effect, so there it can't be fresh. The glossary now says the same.

## D2. A cycle source without its edition is stale

A source's maximum age says whether it publishes in cycles, and each load says its edition.
A cycle source loaded as if it had none reads as stale at once, so a forgotten edition can't
lift the cap. Weighed: the cycle carried by the load, where forgetting it would.

A maximum age or a cycle of zero, or below it, also makes a load stale at once, so neither is an
error here. Refusing to register such a source is air-lny.1's.

## D3. An edition that hasn't taken effect can't be loaded

The bead doesn't name it. The FAA puts its next edition up before it takes effect
(air-1md.3), and serving it early would answer from airspace that isn't in effect yet. An
edition with no date is rejected too. Both fail the load, which leaves the last one in place.

## D4. A source that confirms data air never loaded stays never loaded

`ConfirmedAt` restarts the age only of data air holds. `fetch` already refuses a `304` it
didn't ask for, so this only guards against our own mistake.

## D5. The coverage's edge is inside it

A query that runs along the edge, or is a point on it, is inside: the source describes its
region up to the edge. Anything beyond it by more than rounding is outside.

## D6. A coverage is held to an airspace's rules for geometry

`NewCoverage` uses `NewLateralBoundary`, so a coverage has a well-defined inside, and at most
the default 20 polygons. Weighed: size limits of its own, which nothing needs until
air-1md.4 rules a region with more.

## D7. A query across the antimeridian must be covered on each side

Geometry here is planar, so the query is cut at 180° and both parts must be inside. A query
that starts or ends exactly on that meridian leaves a part without width on its other side,
so a coverage that reaches only one side of it calls the query outside. That fails safe, and
a coverage that crosses the meridian touches both.

## D8. Age runs by the wall clock

A load holds its times in UTC, which drops Go's monotonic reading. That clock stops while a
Linux host is suspended, so data would read as younger than it is by the length of the
pause. The cost: a wall clock set back makes data read as younger by that much, until the
source's next check. Weighed: counting stale by either clock, which would need both kept for
each load, and a stored load has only the wall clock's.

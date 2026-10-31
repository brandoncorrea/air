# Performance

Spend only what the work needs. Having the budget isn't a reason to use it.

## Before You Optimize

- **Design for the largest dataset and the most complex geometry,** not the typical
  one: every airspace in the country, and a polygon that traces a coastline.
- **Measure first,** with a benchmark, a profile, or a query plan, on realistic data. A
  search that's fast over ten polygons can crawl over a national dataset.
- **Fix the algorithm first:** do less, do it once, or do it ahead of time. Faster code
  comes last, and more memory or a longer timeout never fixes slowness.
- **Cache only what's still expensive and rarely changes,** and never past the data's
  freshness (see "Provenance and Freshness" in `docs/standards/airspace-data.md`).

## Requests

- **Keep every request under 100 ms of server time,** at the maximum page size, on the
  full dataset. Reading one airspace takes milliseconds.
- **Search in one query, with a spatial index,** never one query per row. Test cheap
  bounding boxes before exact intersections.
- **Index what a new query filters or sorts on,** and check its plan with `EXPLAIN`.
- **Page every list,** with a maximum page size.
- **Stream a large response** rather than build it whole in memory.
- **Compress responses.** GeoJSON is mostly digits and shrinks severalfold.

## Fetching Sources

- **Fetch on the source's terms:** never more often than it publishes, allows or asks,
  within its rate limits and terms of use, and with concurrent requests capped.
- **Derive each poll interval from the source's maximum age:** often enough that one
  failed fetch doesn't make the data stale, and no more often.
- **Ask what changed** with `ETag` or `If-Modified-Since`, and never download an
  edition we already hold.
- **Prefer a feed the source pushes** to polling it.
- **Fetch each source once, however many instances run,** and never inside a request.
- **Back off when a source struggles,** honoring `429`, `503` and `Retry-After`, with
  jitter and a cap. The maximum age and our own `503` protect clients; retrying harder doesn't.
- **Name the service in `User-Agent`,** with a contact URL, so a source's operator can
  reach us before blocking us.

## Loading Sources

- **Do the expensive work once per load,** not per request: validating, densifying
  arcs, computing bounding boxes, and indexing.
- **Keep transactions and locks short.** Never hold one across a fetch.
- **Give every goroutine an owner and a stop condition.**

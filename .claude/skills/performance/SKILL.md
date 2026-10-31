---
name: performance
description: Find and fix what makes the service slow or wasteful, like slow requests, spatial queries no index serves, geometry work repeated per request, responses held whole in memory, and sources fetched more often than they change. Use when asked to audit, profile or speed up a request, a query, or a source fetch or load.
---

# Performance

Read `docs/standards/performance.md` first.

## Modes

- **Asked to audit or review:** report findings, and change nothing.
- **Asked to fix:** fix findings in rank order, measuring before and after, with the tests
  green throughout. Every finding you leave open goes in the handoff, with its rank.

## Audit

1. **Measure before you judge.** A finding needs a number: a request's time, a query
   plan, an allocation count, a test's duration.
2. **Look where time and memory go:**
   - a request over 100 ms;
   - a source fetch inside a request;
   - one query per row, or a spatial query no index serves;
   - an exact intersection with no bounding-box test before it;
   - validation, densification or indexing repeated per request instead of once per load;
   - a response built whole in memory.
3. **Look at what each fetch costs its source:**
   - a poll more often than the source changes or allows;
   - a fetch without a conditional request, or from every instance;
   - a retry that ignores `Retry-After` or doesn't back off;
   - a `User-Agent` that doesn't name us.
4. **Prefer the algorithmic fix:** do less, do it once, or do it ahead of time. Faster
   code comes last.

## Tools

- **Benchmarks and profiles,** at realistic sizes like the national dataset and its
  most complex polygon: `go test -bench . -benchmem ./<pkg>`, and add
  `-cpuprofile cpu.out` to read where CPU goes with `go tool pprof cpu.out`.
- **Query plans,** with `EXPLAIN ANALYZE`, judged against a full dataset, not a
  near-empty one.
- **Slow tests,** which can point to slow code:
  `go test -json -count=1 ./... | go tool gotestsum tool slowest --threshold 10ms`.

## Findings

Rank each finding:
- **P0:** takes the service down, or makes it answer `503` for data it could vouch for.
- **P1:** breaks a rule in the performance standard.
- **P2:** should be fixed.
- **P3:** polish.

For each, give the location (`file:line`), the measurement, the cause, the fix, and the
gain you expect. After a fix, measure again and report both numbers.

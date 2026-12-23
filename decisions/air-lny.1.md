# air-lny.1 — Hold source snapshots in memory and swap them whole

## D1. A source nobody registered reads as never loaded

Changes what a client is told about airspace, by an error rather than an empty answer. A
caller requires a source by naming it to `Read`, so one that nothing loads fails with
`ErrNeverLoaded`, registered or not. The list of required sources stays with `cmd/air`
(air-lny.5). `Swap` refuses an unregistered source, whose maximum age nobody stated.

## D2. The store reads the clock, not its caller

`Read` judges freshness at the moment it runs. Weighed: an instant passed in, where a search
about tomorrow could pass tomorrow, or a slow request the time it started.

## D3. `Read` and `Swap` take a `ctx` and can fail

Memory needs neither, but PostGIS does, and a caller written against a store that can't fail
would have no path to a `503`. A cancelled `ctx` fails both here too.

## D4. A minimum count is at least 1, and a shrink threshold is between 0 and 1

A minimum of 0, or leave to lose every airspace, is a check that can't fail. So a source that is
rightly empty at times can't be registered; if air-1md.4 rules that one is, this has to change.
The store only requires these numbers and the coverage: air-lny.3 applies the numbers, and
air-ja0.4 the coverage.

## D5. The store holds no edition ahead of its time

air-lny.5 fetches and builds the next edition early, keeps it, and swaps it in the instant it
takes effect, which costs one pointer. Requests in the moment before that swap get a `503`.
Weighed: a second slot in the store that takes over by the clock. It closes that gap, but
needs a load of an edition not yet in effect, which air-d1x.8 D3 refuses.

`Swap` refuses a snapshot whose load is dated after now, and the PostGIS store must too: the
next edition would otherwise be read before it takes effect. `NewEditionLoad` can't tell, since
it only compares the times it is given. A timer can also fire early, by a wall clock set back
since it was set, so air-lny.5 must try a refused swap again (review round 1, F1).

`NewEditionLoad` counts age from the instant it is given. An edition fetched days ahead would
then read as checked at the swap, so air-lny.5 must ask its source again before swapping.

## D6. Left to the beads that need them

- **A `304`.** Restarting the age of the data a source confirms (`Load.ConfirmedAt`) takes a
  method on the store, since a stale snapshot can't be read back: air-lny.5.
- **Applying the thresholds.** `Swap` checks neither. air-lny.3 needs each source's from the
  store, and the last load's count even once that load is stale, which `Read` won't give.
- **An older load replacing a newer one.** The last `Swap` wins, which is safe while one
  goroutine loads each source. air-wx3.5 compares versions across instances.

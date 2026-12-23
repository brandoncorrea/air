# air-wx3.2 — Store source snapshots in PostGIS with a whole swap

## D1. A swap is one transaction that deletes and copies

It locks its source's row in `snapshots`, deletes that source's airspaces and copies in the
next ones. The snapshot is complete before the transaction begins, so no fetch can hold it open.
A reader is never blocked and sees the last snapshot until the commit; only another swap of the
same source waits.

Measured on this container: 0.3 s for 50 TFRs, and 6 to 10 s for the FAA's largest layer, 381,000
facility map cells, during which the slowest page of 1,000 took 14 ms. Weighed: writing the next
airspaces unseen, then moving a pointer in a transaction of milliseconds. The write is as long a
transaction either way, nothing waits for the shorter one, and a crash between the two leaves
airspaces that something has to find and delete.

A swap leaves the rows it deleted for autovacuum, so three swaps in a row of the largest layer
grew its table from 352 MB to 1,017 MB (review round 1).

## D2. All but the ID and the boundary is one `jsonb` column

SQL will filter by source, box and ID alone, and times are judged in Go (air-wx3.3), so nothing
else needs a column. The record is typed in Go. A vertical limit keeps its value, unit and
reference there, each by name, since the domain's own numbers for them can change. Weighed: about
25 columns, most of them null in any one row.

Changes what a client is told about airspace, by an error rather than a guess: a record in any
form but the one this version writes fails the whole read, until the source's next load replaces
it. So a change to the record's form needs a migration, or a load, before it answers, and an
instance on the last version can't answer from what one on the next has loaded. A read writes
each record again and compares the two, so a member that is unknown, renamed or missing is an
error (review round 1, F1). That takes 12 µs a record, about 12 ms on a page of 1,000. Weighed:
`json.RejectUnknownMembers` alone, at a quarter of the time for the whole decode, which would
still read a ceiling whose value is missing as 0 ft.

## D3. A read builds each airspace again, but doesn't check its inside again

`airspace.New` runs on every record, so a missing limit or time is an error. The boundary's
inside was checked when it was loaded, and checking it takes 50 ms for the longest coastline
(air-d1x.3 D6), so `LateralBoundaryFromWKB` skips that and says never to give it a source's data.
WKB holds float64s, so coordinates come back bit for bit.

An airspace now keeps its distinguisher, which its ID can't be made again without. A row whose ID isn't the one its record makes is an
error, since a search resumes after the row's and a client holds the airspace's (review round 1,
F2). So a change to how IDs are made also needs a load before it answers.

## D4. A load's times keep microseconds

`timestamptz` holds no finer. They round down, so data goes stale up to a microsecond early,
never late. An airspace's own times are in the `jsonb`, exactly.

## D5. Both stores ask one `Registry` what is fresh and what may be swapped in

Weighed: a copy of those rules in each store, which could come to disagree about when to answer
an error. A repeated ID stays apart: the memory store looks for one, and here the primary key,
on source and ID, refuses it as `ErrRepeatedID`.

## D6. The contract for `Read` and `Swap` runs without a fake clock

A `synctest` bubble can't hold a database connection, so the shared tests date their loads in the
past or the future instead. The exact instants stay with `airspace`'s tests of freshness and the
memory store's own test of an edition fetched ahead.

## D7. Five `//nomutant` directives in test support

`.gremlins.yaml` excludes paths containing `test/`, but `mutation/changed.sh` names a changed
support package to gremlins directly, and a path inside it no longer matches. Its mutants then
count as not covered and fail `make mutate`. The gate isn't this bead's to change, so the lines
carry directives, which hide nothing the configuration meant to mutate. Once the script leaves
such packages out, they can go.

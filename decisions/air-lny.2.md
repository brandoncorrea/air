# air-lny.2 — Search a snapshot in memory

## D1. A page is what its caller takes, and the next starts after its last ID

`Search` yields matches in order of ID, and `Query.After` resumes one. There is no limit in the
query, so no store can cut a page short before every filter has run: a caller that filters by
time takes results until its page is full. That also leaves the time rule, the page size and
the page token to air-ja0.1 and air-ja0.5. Weighed: a limit in the query, which needs the time
filter in there too, or a page could come back empty while matches remain.

The contract suite takes 10 matches from one search, so it can't see a store that stops after
more. One that reads in batches needs a batch size its test can lower below that.

An ID resumes only the snapshot it came from. After a swap, a page can miss an airspace, which
is why air-ja0.5's token names the snapshot. Nothing exposes a snapshot's identity yet.

## D2. A snapshot that repeats an ID is refused

Changes what a client is told about airspace, by keeping the last snapshot, which goes stale
and answers an error. A page that ended between two airspaces with one ID would hide the
second. air-d1x.7 D1 gives this check to air-lny.3, which can say which records clash and
apply the record policy; `Swap` refuses what gets past it. The PostGIS store needs a unique
key that returns `ErrRepeatedID`.

## D3. The exact test holds -180° and 180° as one meridian too

Changes what a client is told about airspace, as air-d1x.2 D3 ruled for boxes. Geometry is
planar in simplefeatures as in PostGIS, so a box that touches the meridian is tested along
both of its longitudes. The contract suite has a case from each side.

## D4. `Search` doesn't check the source's coverage

A search outside it yields nothing, with no error. Whether to reject such a query or say what
the answer covers is the API's to decide, and air-lny.1 D4 leaves it to air-ja0.4. The comment
on `Search` tells its caller.

## D5. Freshness is judged once, as the search starts

A search keeps to the snapshot it started on, through a swap and past its maximum age. Weighed:
judging again at each result, which would fail an answer that was right when it was asked.

## D6. No spatial index

Testing 381,000 boxes one after another takes 2.4 ms, so an index would save little and add a
structure to build on each load. A benchmark holds the numbers, on the facility map's count of
cells and a coastline as long as the FAA's longest.

# air-lny.4 — Fetch from a source within safe bounds

## D1. An unchanged answer is an error, `ErrNotModified`

A boolean beside a nil error could be missed, and the caller would take an answer it never
read for a load that found no airspace. A missed error only fails the load.

## D2. The caller keeps the `ETag` and `Last-Modified`, not the client

`Get` returns them only once the reader has accepted the whole answer, and the caller sends
them back as `Held`. A client that remembered them itself would send them after a load that
failed validation, and the source's 304 would then vouch for data nobody holds. For the same
reason, a 304 to a request that held nothing is a failure, not `ErrNotModified`.

## D3. Only a 200 is read, and only a whole one

Any other status fails, 206 included, since its body is part of an answer. Once the reader
is done, `Get` reads whatever is left, so an answer cut short or over its size limit fails
even when the reader stopped early or dropped the error. What HTTP can't reveal is an answer
with neither a length nor chunks whose connection closes early; air-lny.3's minimum counts
are the guard there.

## D4. `http.MaxBytesReader` caps an answer, not `io.LimitReader`

`io.LimitReader` ends an over-long body as if it were whole. `MaxBytesReader` fails instead,
so `docs/standards/security.md` names it for every response we read. It counts decompressed
bytes.

## D5. The defaults: 1 minute, 64 MiB, 4 at once, 10 redirects

None is measured against a source, since this bead's tests reach only local servers. Each
source's bead can set the first three. 64 MiB leaves room for a page of 2,000 detailed
polygons while bounding what one answer can cost; 10 is net/http's own number, which a
`CheckRedirect` of ours switches off.

## D6. The timeout starts when a request's turn does

Waiting for one of the 4 turns isn't the source's slowness, and counting it would fail the
last of a long run of TFR details for having been last. The caller's `ctx` bounds the wait.

## D7. A redirect must keep the scheme, host and port

The bead says host. A redirect to `http` on the same host would drop TLS, and another port
is another server.

## D8. A base URL is a scheme, a host and a path

One with a user, query or fragment is rejected at startup, where dropping it silently would
fetch something other than what was configured. No error quotes a password in one.

## D9. The contact URL is the GitHub repository

It is public, and its issues reach the owner without publishing an email address (R10).

## D10. `ErrBackOff` says to back off, not for how long

The bead asks for no more. Reading 429, 503 and `Retry-After` is air-lny.6's, and until
then they fail like any other status.

## D11. A path with a `..` segment is refused, escaped or not

From the review of air-lny.4 (round 1, F4). `url.JoinPath` would climb out of the base URL,
and `url.PathEscape` leaves `..` as it is. ArcGIS puts the organization in the path, so
climbing out could fetch someone else's data. A `..` that stays below the base URL is refused
too, since no caller needs one.

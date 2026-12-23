# Security

Trust nothing that crosses one of these trust boundaries:

- **Requests to the API,** from anyone: paths, queries, headers and bodies.
- **Data from a source.** The FAA is authoritative about airspace, not about the bytes
  that reach us: a load can be truncated, malformed, stale, or not the FAA's at all.
- **Responses to our own calls,** to a source or anything else.

Here a security bug can tell an aircraft it's clear of airspace it's inside.

## Validating Input

Validate once, at the trust boundary, and convert to domain types there: a bounding
box, a vertical limit, a `time.Time`. Past it, don't check again. Check in this order,
so cheap rejections come first:

1. **Shape:** the input parses, required fields are present, and formats, enum values,
   ranges and sizes hold. No clock, no store.
2. **Meaning:** rules across fields, and the rules in `docs/standards/airspace-data.md`:
   rings close, a floor sits below its ceiling, a window ends after it starts. May read
   the clock.
3. **State:** what the request refers to exists, and any version it names is current.
   Needs the store.

- **Decode into a request type, never the stored type,** and into the most specific Go
  type (`time.Time`, `int32`), not a `string` you parse by hand.
- **Report every problem at once** with `errors.Join`, not just the first.
- **An absent required field is an error, not a zero value.** An optional field is a
  pointer, so absent and empty differ.
- **Normalize form, never meaning.** Reorienting a ring's winding is form; clamping a
  latitude or rounding a floor is meaning. Reject a value you'd have to repair.
- **Never pass caller or source input to a `Must*` function.**
- **Cap every size a sender controls:** the request body and each response we read (both
  with `http.MaxBytesReader`, which fails where `io.LimitReader` cuts short), positions per
  ring, rings per polygon, polygons per geometry, the page size, and a search's area. Each
  cap has a name and a default.
- **Query a database with parameters only.** Geometry from input reaches SQL as a
  parameter, never as WKT spliced into the query.

## The Service Builds Entities

A caller supplies only what it controls: for a read, its filters and paging; for a
write, the airspace's definition (geometry, vertical limits, schedule). The service
supplies everything else, including IDs, versions, timestamps and provenance.

- **Build an entity with a keyed literal, one field per line,** so a reader sees where
  each value came from. Never store a decoded struct.
- **An update assigns only the fields the caller may change,** each by name.
- **A source adapter builds entities the same way.** The source's record is input; its
  identifiers are provenance, never our IDs.
- **Give a body a named type,** never `map[string]any`, so the compiler and a reader
  see every field.

## Outbound Calls

- **Build a URL from a configured base URL with `net/url`.** Follow a URL found in a
  source's data only after checking its scheme and host against the configuration, and
  never follow a redirect off that host.
- **A source's base URL is `https`,** or `http` on loopback.
- **Verify TLS,** and a published checksum or signature when the source offers one.
- **Give every call a timeout and the caller's `ctx`.**

## Loading Sources

- **Validate a whole load before it replaces the last one.** A load that fails
  validation, or one implausibly smaller than the last by a named threshold (a truncated
  download that still parses), leaves the last good snapshot in place. Nothing is ever
  served from a partial load.
- **Serve the last good snapshot until it goes stale,** then answer `503` for what
  depends on it. See "Unknown Is Never Empty" in `docs/standards/airspace-data.md`.
- **One source's failure never touches another's data,** and never fails startup.

## Errors

When the API adopts a specification, its error shapes and status codes win. Otherwise:

- **Answer with RFC 9457 problem details** (`application/problem+json`).
- **Choose the status by cause:** `400` for a malformed request or an invalid query or
  path parameter; `422` for a well-formed body that breaks a rule; `404`; `406` when we
  can't produce what `Accept` asks for; `412` when `If-Match` names an old version;
  `413`, `415` and `429`; and `503`, with `Retry-After` when we know it, when we can't
  vouch for the answer.
- **Write every message for the caller:** what was wrong with the input, never a
  wrapped internal error, a file path, a stack trace, or a source's own error text. Log
  the detail.
- **Write every response through one helper,** which sets the media type:
  `application/geo+json` for GeoJSON and `application/problem+json` for problems.

## Logs and Traces

- **Never log or trace a credential:** a token, an `Authorization` header, a client secret.

## The Server

- **Set `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout`.** An
  unbounded server is a slowloris target.
- **Drain in-flight requests on shutdown,** within a deadline.

## Concurrency

- **Guard state that goroutines share,** the store and caches included, or confine it
  to one goroutine, and say which in a comment on the field.
- **Make check-then-act atomic:** read the version, compare, and write as one step.
- **Swap a source's new snapshot in whole.** A reader sees the old one or the new one,
  never a mix.

## Supply Chain

- **`go tool govulncheck ./...` reports nothing reachable.**
- **Commit `go.sum`.** `go mod verify` passes, and `go mod tidy` leaves no diff.
- **Commit `acceptance/uv.lock`,** and `pip-audit` reports nothing.
- **Keep secrets in the environment,** never in source code; `.env` stays out of git.

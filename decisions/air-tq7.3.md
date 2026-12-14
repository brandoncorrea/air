# air-tq7.3 — Serve HTTP with bounded timeouts and a drain on shutdown

## D1. The defaults: 5 s, 10 s, 30 s, 2 min, and a 10 s drain

- `ReadHeaderTimeout` 5 s: a GET's headers take well under a second even on a slow
  link, so a client still sending them after 5 s is cut off.
- `ReadTimeout` 10 s: the first release is read-only (R1), so no request carries a body
  worth waiting long for.
- `WriteTimeout` 30 s: it runs from the end of the headers to the end of the response,
  handler included, so it leaves a slow client time to read a full page while still
  bounding one that reads slowly on purpose.
- `IdleTimeout` 2 min: longer than the 60 s a load balancer commonly keeps an idle
  connection, so the server doesn't close one the balancer is about to reuse.
- The drain's 10 s, a constant, since nothing sets another: requests take under 100 ms
  (`docs/standards/performance.md`), and 10 s is well inside the 30 s a container
  platform commonly waits after `SIGTERM`. App Platform's own grace period wasn't
  checked; the deploy should confirm it is longer.

## D2. `AIR_ADDRESS` sets host and port, `localhost:8080` by default

Loopback by default, so a run nobody configured isn't reachable from the network: fails
safe. Port 8080 because the UI's dev server sends its calls there (`README.md`). One
variable for host and port, not a port alone, because a container must change the host
too: the deploy sets `AIR_ADDRESS=:8080` or the like.

## D3. `Serve` refuses a `Config` without a `Handler` or a `Logger`

`CLAUDE.md` rule 3 says not to handle a condition no code path reaches, and no caller
omits either. But `docs/standards/clean-code.md` has a `Config`'s constructor return an
error for a missing required field, and without a `Handler`, net/http answers from
`http.DefaultServeMux`, where any imported package can add a route (`net/http/pprof`
does). Refusing is the answer that fails safe.

## D4. What net/http logs goes under `"error"`, at ERROR

net/http writes its own errors, like a handler's panic, to `http.Server.ErrorLog`, a
`*log.Logger`. A small `slog.Handler` moves each line under `"error"`, with the fixed
message `net/http reported an error`, so every error is under the same key (the bead,
and `docs/standards/clean-code.md`) and `sloglint`'s static messages hold. It embeds the
logger's handler, so its `WithAttrs` and `WithGroup` return the unwrapped one;
`slog.NewLogLogger` never calls them.

## D5. air logs JSON to stderr

So a deploy's log search can read the fields. `protectedpaths` logs text, for a person
at a terminal.

## D6. `MaxHeaderBytes` stays at net/http's default

The bead names the four timeouts. Headers are already capped by
`http.DefaultMaxHeaderBytes` (1 MB), a named default, as `docs/standards/security.md`
asks of every size a sender controls.

## D7. When serving fails, `Serve` returns without hanging up on open connections

`http.Server.Serve` fails only when its listener does, which a TCP listener all but
never does. `cmd/air` exits on that error, which closes every connection, so hanging up
first would add code, and a test, for what the exit already does.

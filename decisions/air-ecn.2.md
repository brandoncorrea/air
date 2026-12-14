# air-ecn.2 — Serve air's health and version from a container

## O1. `/version` reads the commit from `AIR_COMMIT` at run time (orchestrator)

The orchestrator's ruling, not the owner's (`20261214T202720Z-orchestrator-O1.md`).
App Platform can't tell a Dockerfile build its commit: `${_self.COMMIT_HASH}`, the
commit the build used, is a bindable variable, and those reach a Dockerfile app only at
run time. So the deploy binds `AIR_COMMIT` to it, and no build argument sets it as well:
two mechanisms for one value, with nothing to set the second. Anything but a full
40-character lowercase hex ID answers `unknown`, an unresolved binding included.

## O2. The image check moves to the deploy, and a preflight answers only on air's routes (orchestrator)

The orchestrator's ruling, not the owner's (`20261214T204756Z-orchestrator-O2.md`), on
review round 1's F2 and F3.

- **F2:** "docker build runs and the image answers /health and /version" is checked when
  App Platform first builds the image from `master` (air-ecn.5 and air-ecn.6), by the
  mayor probing https://air-api.bwawan.com. The owner hasn't said whether an agent may
  start Docker here, and a failed build there deploys nothing. Everything short of the
  build still binds this bead. If the owner allows Docker before this lands, the
  reviewer builds and runs the image then.
- **F3:** any other path gets `404` whatever the method, as criterion 3 says, so a
  preflight is answered only on `/health` and `/version` (D4). One answering `204` on a
  path air doesn't serve is harmless, but it is an answer on a route that doesn't exist.

## D1. Both routes answer JSON, and `/health` says `{"status":"up"}`

JSON so the UI (air-ecn.7) reads both the way it will read the rest of the API.
`/health` says only that the process is up. Words like `ok` or `healthy` could read as
if air vouched for airspace, and no source is loaded.

## D2. The bodies are marshalled once, at startup, and a failure panics

Both bodies are fixed for the life of the process, so `Register` marshals them up front.
`json.Marshal` returns an error that `errcheck` won't let go unhandled, but a struct of
strings fails only on invalid UTF-8, which `vouchedFor` rules out. So a failure is a
broken invariant, and it panics at startup (`docs/standards/clean-code.md`, Errors),
never on a request.

## D3. Origins match exactly, and air refuses one no browser would send

A page's `Origin` must equal a configured origin, so a wildcard can't mean "any". At
startup air refuses an entry that couldn't match, rather than letting it fail closed
unseen: a wildcard (bare or in a host), a path or trailing slash, a user, capitals, no
host, a scheme other than `http` or `https`. `http` stays allowed for a page on this
machine. A default port written out (`:443`) isn't caught; it would never match, which
fails closed. The list takes commas, spaces or both, so neither habit fails.

## D4. A preflight from an allowed origin is answered only for a request air answers

`cors` answers a preflight itself when air's routes answer the method it names, on its
path; any other `OPTIONS` goes to the routes, which answer `404` off `/health` and
`/version` and `405` on them (O2). `GET` and `HEAD` are CORS-safelisted methods (Fetch,
CORS-preflight fetch), so the answer needs only `Access-Control-Allow-Origin` and an ok
status. Air sends no `Access-Control-Allow-Methods`, `-Headers` or `-Max-Age`: listing
no headers holds a page to the safelisted ones, and air has no other method to offer.

## D5. Every answer carries `Vary: Origin`

So a cache never serves an answer without `Access-Control-Allow-Origin`, or with another
origin's, to a page at an allowed origin.

## D6. 404 and 405 stay ServeMux's `text/plain`

Problem details for unmatched routes and methods are air-ja0.2's, which waits on the API
contract (air-ja0.1). ServeMux also redirects an unclean path (`//health`) to its clean
form, as net/http documents; it isn't another route.

## D7. `X-Robots-Tag` covers every answer a handler writes

`server` sets it ahead of every handler, so 404s, 405s and preflights carry it too. What
net/http answers on its own, before any handler, to a request it can't parse (a `400`, a
`431`) carries none; no crawler indexes those.

## D8. The image

- **Build:** `golang:1.27.5-trixie`, the Go `go.mod` names. Its `GOTOOLCHAIN=local` fails a
  mismatch rather than downloading another Go. `-trimpath` keeps local paths out;
  `-s -w` makes it smaller. No `go mod download` layer: it would fetch the tools' modules
  too, which air doesn't build.
- **Run:** `gcr.io/distroless/static-debian13:nonroot`. No shell or package manager, and
  it carries CA certificates for the sources air will fetch. `USER 65532:65532` repeats
  its non-root user, numerically, so the image stays non-root if the base changes.
- **Context:** `.dockerignore` lets in only `go.mod`, `go.sum` and the non-test Go files
  under `cmd/` and `internal/`. An allowlist, so a new secret or local file stays out
  without anyone listing it.

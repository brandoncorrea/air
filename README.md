# Air

An open-source service that provides airspace data.

## Prerequisites

- Go 1.27.5 or later
- [golangci-lint](https://golangci-lint.run/docs/welcome/install/) 2.16.0
- make
- jq, for the supervisor's tests
- On Linux, a C compiler, for `go test -race`
- PostgreSQL with PostGIS, for the tests: `brew install postgresql@18 postgis`, or
  `apt install postgresql-postgis`. A cloud session or a GitHub Actions runner that lacks
  it gets it from `make test-database`.

`make check` runs the checks, and needs the network for `govulncheck`. `make mutate` runs
mutation testing on what a branch changes since `origin/master`, and `make mutate-all` on
everything.

Each of them first runs `make test-database`, which starts a PostGIS server for the tests
unless it is running. Run it yourself before `go test`. The server is apart from any other
on the machine: it takes no port, and keeps everything in `/var/tmp/air-test-database-<uid>`.
To stop and delete it:

```sh
server=/var/tmp/air-test-database-$(id -u)
kill -INT "$(head -n 1 "$server/.s.PGSQL.5432.lock")" &&
while [ -e "$server/.s.PGSQL.5432.lock" ]; do sleep 1; done
rm -r "$server"
```

## Running Air

```sh
go run ./cmd/air
```

It serves `GET /health` and `GET /version` until it gets `SIGTERM` or Ctrl-C, and
reads these settings from the environment:

| Setting | Default |
|---|---|
| `AIR_ADDRESS`: the `host:port` air listens on | `localhost:8080`; the image sets `:8080` |
| `AIR_ALLOWED_ORIGINS`: the origins whose pages may read air's answers | none |
| `AIR_COMMIT`: the commit air was built from | none, so `/version` answers `unknown` |

`AIR_ALLOWED_ORIGINS` takes origins as a browser sends them, like `https://air.bwawan.com`,
separated by commas or spaces. A deploy on App Platform binds `AIR_COMMIT` to
`${_self.COMMIT_HASH}`.

`docker build -t air .` builds air's image from the `Dockerfile`.

## The UI

`ui/` holds a web UI for air. It needs Node.js 26 or later.

```sh
cd ui
npm ci
npm run dev
```

It reaches air at `http://localhost:8080`; set the `AIR_URL` environment variable to use
another. `make -C ui check` runs its checks, and needs the network for `npm audit`. Its
browser tests run in Playwright's Chromium: `npx playwright install chromium --only-shell`
installs it.

`docker build -t air-ui ui` builds the image App Platform deploys, from `ui/Dockerfile`,
and `docker run --rm -p 8081:8080 air-ui` serves it at `http://localhost:8081`. Built
for production, it calls `https://air-api.bwawan.com`, never a local air.
`make -C ui image-check` builds and runs the image to test what nginx serves, so it
needs Docker.

`make -C ui preview` builds the bake-off page into `ui/preview/dist`, the files the
owner's session publishes (`docs/standards/ui.md`, Bake-offs).

## The Supervisor

A launchd agent keeps the factory running while this Mac is on AC power and online. It
holds `caffeinate -s`, keeps Remote Control running in the main checkout, and every two
minutes starts the mayor as a background session if none is running and replaces it
after a day. When the mayor it started stops, it resumes it, telling it to catch up only
if a bead is in flight or mail has come since its last turn.

`.claude/settings.json` gives the mayor, like every session in the checkout and its
worktrees, `CLAUDE_CODE_RETRY_WATCHDOG=1`, so it waits out a usage limit instead of
failing its turn.

```sh
claude                          # once, in the main checkout, so Claude trusts it
sh supervisor/install.sh        # from the main checkout; again to change a setting
sh supervisor/uninstall.sh      # stops the agent, Remote Control and its mayor
```

It runs with the `PATH` `install.sh` ran with, which must find `claude`, `bd` and `jq`.
Its logs are in `~/Library/Logs/air.supervisor/`. `install.sh` reads these settings
from the environment:

| Setting | Default |
|---|---|
| `AIR_SUPERVISOR_LABEL` | `air.supervisor` |
| `AIR_CHECKOUT` | the main checkout |
| `AIR_MAYOR_NAME` | `air-mayor` |
| `AIR_MAYOR_PROMPT` | `/mayor` |
| `AIR_MAYOR_CATCH_UP_PROMPT` | tells a resumed mayor to read what changed while it was stopped |
| `AIR_MAYOR_MODEL` | `opus`; empty leaves it to Claude Code's settings, then its default |
| `AIR_MAYOR_EFFORT` | `high`; empty leaves it to Claude Code's settings, then its default |
| `AIR_MAYOR_MAX_AGE_SECONDS` | `86400` |
| `AIR_REMOTE_CONTROL` | `claude remote-control --permission-mode bypassPermissions` |

`go test -tags live -run TestLive -v -timeout 20m ./supervisor` runs the supervisor under
launchd with stand-in names. It starts real sessions on Haiku, so `make check` compiles
and lints it but never runs it.

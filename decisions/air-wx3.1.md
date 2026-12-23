# air-wx3.1 — Run a migrated PostGIS schema in `make check`

## D1. pgx is the driver, and goose runs the migrations

Neither is heavy, so neither needed asking for (`CLAUDE.md`, rule 7). pgx v5 compiles in
three small modules besides itself. air-wx3.2 can use its `CopyFrom` and binary geometry, and
air-wx3.3 its rows. `lib/pq` is lighter still, but it has neither.

goose v3, as a library, compiles in three small modules, embeds SQL files, and takes a lock so
that two instances can't migrate at once. Weighed: tern, from pgx's author, whose library pulls
in sprig and ten modules behind it; golang-migrate, whose lock is as good but which leaves a
database marked dirty for a person to fix after a failed migration; and a runner of our own,
which would be a second thing to keep right. goose needs `testify` 1.12.1 and
`go.yaml.in/yaml/v3` 3.0.6, so both rise here.

## D2. The tests start a server of their own, reached by a Unix socket

`make test-database` runs `testdatabase/start.sh`, and `make check`, `make mutate` and
`make mutate-all` run it first. It makes a cluster from whichever installed Postgres has
PostGIS, so it is the same on the Mac, a runner and a cloud container, and never touches a
database someone uses. The socket is in a folder only its user can open, so there is no
password to leak and no port to clash over, and every worktree shares it. Weighed: the
machine's own server, which has another name, version and set of roles in each place; and
Docker, which doesn't run on the Mac or in a cloud container.

## D3. The script installs PostGIS, but only where the machine is thrown away

With `CI=true` or `CLAUDE_CODE_REMOTE=true` it installs `postgresql-postgis` from Ubuntu's
signed archive, about ten seconds. Anywhere else it says what to install. A workflow step
would not have done for this bead's own merge: the run uses `master`'s copy of the workflow
(J5), which has no such step until after it lands. So `check.yml` doesn't change.

## D4. The schema holds only what this bead asks for

`airspaces` has an ID and a lateral boundary. Always a `MultiPolygon`, since
`airspace.LateralBoundary` is one, and the column refuses any other type or SRID. air-wx3.2
adds the rest with the store that needs it, and can still edit the first migration: no
database keeps it until air-wx3.3 runs migrations at start.

## D5. A malformed connection string is refused without a reason

pgx's error quotes the string with the password masked, but it misses one written
`password = secret`, so `Migrate` drops that error whole. An unreachable database's error
names its host, user and database, which whoever runs it needs, and never the password.

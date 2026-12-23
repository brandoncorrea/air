# air-34z — ui/image.test.ts leaves a hung docker running, and its container and image behind

## D1. Each docker call has the minute, and its test a little longer

`docker` kills its own process at `dockerLimit`, so one mechanism serves the tests, `beforeAll`
and `afterAll`, and the failure names the call that hung. Each test runs one call, so its own
limit, 5 s longer, never fires first. A hang still fails at the minute air-b6v's O1 allows.
Weighed: air-79v's way, vitest's timer and a kill in `afterEach`. It can't reach a hang in
`afterAll`, after which no hook runs, and it would leave a hung `docker run` waiting out
`beforeAll`'s 10 minutes. It is killed as a process group (air-79v D2): `docker build` runs a
plugin. As there, Ctrl-C doesn't reach that group.

`beforeAll` gets the build's 600 s, and a minute each for `docker run`, `docker port` and nginx
to answer.

## D2. The container is named before it runs

A `docker run` that hangs never prints its container's id, so the test names it, and the image,
with a UUID. It was the image's tag alone, with the pid, which a later run or one in another
container can share. Weighed: `--cidfile`, which adds a file to make, read and remove.

The UUID is on the image as a label too. On Docker's overlay2 store, a cached build of the same
files has the same ID as an earlier one, and `rmi --force` deleted that image when it had no
other tag, though a stopped container used it (review round 1, F2). Weighed: plain `rmi`, which
refuses that but fails on an image that was never made or that the first try removed.

## D3. A removal that hangs is repeated until docker says it's done

A `docker rm` or `rmi` that hangs is killed, perhaps with its work undone, so it runs again, and
the hook still fails with the hang. Once isn't enough: a `docker rm` that hung inside docker
carries on there, and another is refused as "already in progress" until it ends (review round 1,
F1). `rmi` waits for the container to be gone, since `--force` only untags an image that a
container still uses, and the image stays with nothing naming it (round 2, F1).

It gives up at two minutes, and then the container and image can stay, still named: nothing but
docker can remove them. `afterAll` has the time of six calls, over O1's minute, since the last
try can start just before each removal gives up. One hang ends it soon after the minute. A
removal that fails without hanging isn't repeated, so a machine without docker fails at once.

# air-q7p — make -C ui image-check runs docker under vitest's 5 s and 10 s limits

## D1. A minute for each of the three, as in air-b6v

Measured in a cloud container with 4 cores. Beside 128 busy loops, the build that copies
out its context took 8 s to 16 s, and failed at vitest's 5 s. Beside 64 it took 3.7 s to
5.4 s, so only some runs failed. `docker top` took up to 0.9 s, and `docker rm` and
`docker rmi` about 2 s together, so those two limits never failed here. They are raised
because a busy Mac slows a test that runs a process far more: one that runs node once took
31 s, and one that runs node and several gits 37 s (air-b6v D2). No docker call was timed
on a Mac.

A minute is air-b6v's figure and its O1's cap. A bound fitted to these times, like 30 s,
would fail a hang sooner, but a test that runs one process has already passed it on the
Mac.

The calls are asynchronous, so vitest's timer fires while one hangs: each of the three,
hung by hand, failed at 60 s with exit 1.

## D2. The limit sits on each test or hook

`dockerLimit` is passed to the two tests and the `afterAll`, as air-b6v D3 has it.
`beforeAll` keeps its 600 s, since it builds the whole image, and the browser test its 60 s.

## D3. Tests left at vitest's limits

The other tests call no docker. The slowest, `the image builds the page to call air at its
production address`, took 3.0 s beside 128 loops, in vite's `resolveConfig`.

## D4. A hung docker process outlives the run

Vitest fails the test but doesn't kill the `docker` it waited on, and a hung `docker rm`
leaves the container and its image behind. That was so before this change, for `beforeAll`
too, and the bead asks only that a hang fail. air-79v kills the hung processes of
`make -C ui check`; doing the same here is a bead of its own.

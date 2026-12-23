# air-79v — A hung process hangs make -C ui check, since the tests that spawn it wait synchronously

## D1. The tests of whole programs spawn asynchronously

`browsers.test.ts` and `mutate.test.ts` await their processes, so vitest's timer fires and each
test or hook fails at the minute air-b6v gave it, however many processes it ran before the hung
one. Weighed: the spawn's own `timeout`, a smaller change. A setup runs four gits and a test up
to seven processes, so to end within the minute each would need the time the others left, worked
out at each spawn. And it kills only the process it started, which D2 shows isn't enough.

## D2. mutate.test.ts ends a hung process's whole group

`mutate.ts` runs git and the Stryker stand-in. Killed by its pid alone, it left a hung git
running, so each process leads a group of its own (`detached`) and `afterEach`, which vitest runs
after a timeout too, kills the group. The cost: Ctrl-C in a terminal doesn't reach that group, so
one pressed while a process is hung leaves it running. One that isn't hung ends by itself.
`browsers.ts` starts no process, so there vitest's `signal` kills it by pid, through `spawn`:
`execFile` ignores `killSignal` when its signal aborts, and sends a SIGTERM that a process can
ignore.

## D3. leftovers.ts stays synchronous, and kills git after 15 s

`make -C ui check` also runs it from `no-leftovers.ts`, where no test's limit applies, so it
needs a limit of its own whether it waits or not. Its tests run git up to three times, and three
times 15 s is within their minute. It is over twice the 5.9 s air-b6v measured for a whole test's
gits on a busy Mac. The kill is SIGKILL, since `execFileSync` goes on waiting for a process that
ignores SIGTERM. Node's own error names the command, `spawnSync git ETIMEDOUT`, and prints its
arguments, so nothing wraps it. The test of it passes a limit of half a second.

The limit is a required parameter, so a caller that drops it fails the type check, and `gitLimit`
holds the 15 s. A test keeps three of them within the tests' minute. It was a default at first,
which nothing failed without (review round 1, F1).

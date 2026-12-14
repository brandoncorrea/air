# air-tq7.8 — Run one mutation run at a time on this machine

## D1. The lock is the operating system's, on a file in the shared git directory

`cmd/mutationlock` takes `flock` on `mutation.lock` in `git rev-parse --git-common-dir`,
then execs the mutation run, which keeps the descriptor. The system frees the lock once
the run and every process it started have ended, however they end: a killed run blocks
nobody, and a run whose first process dies while gremlins goes on still holds it.
Weighed: a lock directory or pid file, which a dead run leaves for the next to judge
stale, racing other waiting runs and fooled by a reused pid; `flock(1)`, which macOS
lacks, and `lockf(1)`, which Linux lacks.

## D2. In Go, with `golang.org/x/sys/unix`

Go runs the same on this Mac and on GitHub Actions, and gremlins mutates it, where a
shell script needs a hand sweep. `x/sys/unix`, already in the module graph through the
tools, clears close-on-exec, which `syscall` can only do through a raw system call.

## D3. A waiting run tries again each second, in no set order

No queue: whichever waiting run tries first once the lock is free goes next. Harvest
added a queue once its runs waited hours; J5 sends each merge's run to GitHub Actions,
leaving only implementers' runs here. Weighed: a blocking `flock`, which can't see
another run take the lock ahead of it, so it would go on naming a run that has ended.

## D4. A waiting run names each run that holds the lock

By its command, pid and worktree's folder, which the holder writes into the lock file.
The folder's name and not its path, so a log in the mailbox holds no path from this
machine. A try that falls in the instant between a run's taking the lock and naming
itself prints an empty or earlier name, put right at the next try.

## D5. A run that can't find its repository's git directory fails

Rather than run without the lock. A fresh clone on GitHub Actions has one, which nothing
else holds: the lock costs a `git rev-parse` and building the command, 0.6 s, or 5 s with
an empty build cache.

## D6. The tests start runs as processes, and run `Run` in theirs up to the exec

The test binary stands in for the command (`TestMain`), since only separate processes
show the lock passing across exec and worktrees, and freed when its holder is killed.
gremlins counts only what a package's own test process runs, so one test runs `Run`
itself, with a command the system can't execute, so its mutants are covered.

## D7. Keeping the lock alive until the exec has no test of its own

Once `Fd` has given `Run` the lock's descriptor, nothing else uses the file, and the
collector may close it before the exec, so the command would run without the lock
(review round 1, F2). `runtime.KeepAlive` after the exec prevents that. A test would need
a hook in `Run` that forces a collection between the two, and a hook only a test uses
doesn't belong in production code (`docs/standards/testing.md`, Test Support). The
reviewer's probe, two collections and a pause before the exec, failed the worktree test
3 runs in 3 without it and none with it.

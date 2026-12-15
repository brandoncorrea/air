# air-clf — TestSuperviseRestartsRemoteControlInTheCheckoutAfterItExits failed once under load

## O1. air-ssp fixes every wait in supervisor/ (the orchestrator's ruling)

The orchestrator's ruling, not the owner's, copied from the mailbox
(`20261215T031613Z-orchestrator-O1.md`). It answers review round 1's F2: the new wait,
like every other in `supervisor/`, reads the fakes' state through helpers that call
`require` on the test's `t` from testify's condition goroutine. air-ssp, widened to
every wait in `supervisor/` and raised to P3, fixes them all; this bead changes none of
them, so the file reads one way. The reviewer's note that `supervise.sh`'s exit status
survives every test is filed as air-pky, outside this bead.

## D1. The test was wrong, not the script

`supervise.sh` logs each start of Remote Control after it begins the run, since the line
names the run's pid, so `started remote control (pid N): it exited with status 0` can
come after the second run has written to `remote-control.runs`. The test waited for that
second run, then read the log at once. A `date` that sleeps half a second, first on the
`PATH` after `testdata/bin`, made it fail every time, as the review saw it. So the test
now waits until it sees both, in either order. Weighed: logging the exit before the
pause, which would order the line before the next run, but would change the log to suit
a test.

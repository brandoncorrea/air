# air-tq7.16 — Leave no supervise.sh running when a supervisor test is killed

## D1. The tests end what they start; the supervisor doesn't watch its parent

A killed test binary runs no cleanup, so each supervisor a test starts has a guard: a
shell in a process group of its own, which kills the supervisor's group when its stdin
closes, as it does when the test ends or its binary dies. `supervise.sh` is unchanged, so
nothing has to tell an orphan from the supervisor launchd runs, whose parent is pid 1.
Weighed: a setting only tests pass, naming a parent for the supervisor to watch, which is
production code for a test's sake and notices only at the next pause.

The live test's supervisor is launchd's, in no group of the test's, so its guard runs
`uninstall.sh` under the test's label and then removes the logs. That stops the stand-in
mayor too, which the next live run, under the same names, would otherwise take for its
own and stop, though it didn't start it (air-tq7.11 O1).

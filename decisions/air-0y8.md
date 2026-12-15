# air-0y8 — The mutation gate passes a mutant whose run TIMED OUT or ERRORED

Judgment calls by impl-air-0y8, 2026-12-15.

## D1. `fail-on: errored, timed-out` in `.gremlins.yaml`

gremlins 0.9.0 leaves TIMED OUT, RUN TIMED OUT and ERRORED out of efficacy and fails on
them only through `--fail-on` (`timed-out` covers both timeout statuses). Each ends with
no verdict, so the run fails on each, in `make mutate` and `make mutate-all` alike. My
first call kept timeouts as detections; O1 replaced it. `flaky` needs `--confirm-kills`,
which neither run uses. `mutation/dependencies_test.go` pins it by running gremlins on a
module with one killed mutant and one that is signal-killed or hangs: exit 12 each.

## D2. A Serve that ignores `Config.Listen` stops the server tests at once

The server.go:77 mutant (`cfg.Listen == nil` to `!= nil`) made Serve bind a real socket
inside a synctest bubble, where a socket never blocks durably: the bubble's clock froze
and the test that dials the pipe waited until the test timeout. Nothing in the bubble can
detect the absence of a listener without time passing, so `TestMain` in
`internal/server/network_test.go` calls Serve once, outside any bubble, with a cancelled
context and a stub `Listen`, and exits 1 if the stub wasn't called. With the mutant the
package fails in 0.13s instead of hanging.

## O1. The orchestrator's ruling, not the owner's

Fail the run on timeouts too: `fail-on: errored, timed-out`. In gremlins 0.9.0 `TIMED OUT`
is a deadline that covers the compile as well, so the phase that used it up is unknown;
gremlins reached no verdict, and unknown fails safe. A test that hangs where it could fail
at once is a slow test: make it fail fast, as D2 does. A timeout that isn't a hang is a
finding: find its cause and file a bead with the log; never rerun to get it green. The
standard carries all three rules, and the YAML comment the first two. `docs/briefs/implementer.md` is unchanged.

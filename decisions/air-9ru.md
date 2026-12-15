# air-9ru — The merge check keeps nothing of a failed UI browser test

## O1. Print, don't upload (the orchestrator's ruling, not the owner's)

The run uploads nothing: an artifact would put a new kind of thing on GitHub, past what
the hard limits allow (R4). A failed browser test's diagnosis goes into the run's own log.

## D1. A Playwright reporter prints it, on GitHub only

`ui/failure-report.ts` prints each failed or timed-out test's `error-context.md` and its
attached pictures, base64 between `-----BEGIN <name> …-----` and `-----END <name>-----`
lines, to be cut out and decoded with `base64 -d`. It is on only when `CI` is set, as it is
on GitHub, so `make -C ui check` needs no change in `check.yml`, and a local failure
doesn't print megabytes of base64. A passing run prints nothing.

Bounds: 64 KiB of error context, 256 KiB per test and 1 MiB per run, counting base64. A
picture past a bound is named with its size and left out.

The pixel helpers in `ui/e2e/app.ts` attach every screenshot they take, so a failed
`toEqual` keeps both pictures it compared (it prints only compressed bytes). Weighed: a
step in `check.yml` that prints `ui/test-results` on failure. Playwright names an
attachment's file by hash there, so a picture's name and its order would be lost.

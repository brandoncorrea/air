# air-tq7.9 — Mutate only what a change touches

## D1. A package's tests are its `_test.go` files and its `testdata`

A change to either mutates the package whole. A test support package (`footest`) is
code to this rule, and `.gremlins.yaml` excludes it from mutation, so a weakened
assertion helper is caught only by the checkpoint's full run, which the bead's design
gives a change in one package that lets a mutant in another survive. Weighed: also
mutating whole every package whose tests import a changed support package, found with
`go list`, for support packages that don't exist yet.

## D2. `BASE` defaults to `origin/master`

The merging agent pushes `master` from a detached checkout, so a local `master` lags
behind. A stale base only widens the diff, and a missing one fails the run. GitHub
Actions names its own (`make mutate BASE=<ref>`), with history back to the merge base.

## D3. A mutant that lives, or that no test runs, fails the run

Both of gremlins' thresholds, test efficacy and mutator coverage, are 100. Efficacy
alone would let a deleted test pass, since its mutants turn NOT COVERED, not LIVED. A
survivor that can't be killed, outside domain logic, takes a `//nomutant:<type> <why>`
directive, because a handover can't justify one in a run that fails on it. Timed-out
and errored mutants don't fail the run (`fail-on` stays unset): a mutant that hangs its
tests hasn't passed them, and a busy machine shouldn't block a merge. A run in which
every mutant times out or errors still fails, with gremlins' exit code 19.

## D4. Each run is given only the packages it mutates

The `--diff` run gets the packages with changed lines and no others, so its coverage run
is theirs, not the module's. A package mutated whole takes its subpackages with it,
since gremlins reads a path as `./<dir>/...`: wider, never narrower.

## D5. Both runs go ahead when one fails

So one `make mutate` shows every survivor. It exits with the failing run's status.

## D6. No git the script runs detects renames, gremlins' own included

gremlins runs its own `git diff --relative --merge-base`, rename detection on. With
several targets it showed a file moved between packages as only the lines the move edited,
so the moved code went untested, even with its only test deleted (review round 1, F1).
`changed.sh` exports `GIT_CONFIG_COUNT=1` with `diff.renames=false`, which replaces
`--no-renames` on its own diff. It overrides any `GIT_CONFIG_*` the caller passes: nothing
here sets them, and air-tq7.2's workflow shouldn't. Weighed: mutating whole every package
that gains a file renamed from another, which takes more script to reach the same place.

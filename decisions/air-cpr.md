# air-cpr — make -C ui mutate times out mutants that aren't hung when the machine is busy

## D1. timeoutMS at two minutes, the same minimum as air-ctn's

Stryker 10.1.1 gives a mutant `timeoutFactor × net + timeoutMS + overhead`, net and overhead
from a dry run on one runner, then runs several at once: one a core, less one past four cores,
so nine here and four on Actions (`mutant-test-planner.js`, `concurrency-token-provider.js`). It
has no minimum of its own, but `timeoutMS` adds to every time limit, so at 120000 none is
under two minutes; its schema names it the option for a busy machine. Two minutes is
air-ctn's figure (O3 there), and more than twice the slowest of air-ylh.26's 72 timed-out
mutants killed by hand at loads of 36 to 150 (55 s). A hang still gets Timeout and fails the
run: an endless loop through mutated code at Stryker's hit limit, at once, and any other in
about two minutes. Weighed: fewer runners when the load is high (slower on every busy run,
and the load can rise after the dry run), a larger `timeoutFactor` (no help to a mutant whose
tests take a second), and a retry (air-ctn O3 rules it out).

## D2. A test pins timeoutMS, rather than a Stryker run

`ui/mutation/stryker.config.test.ts` reads the key from `stryker.config.json`. A test that runs
Stryker could show the time limit itself, but `make -C ui check` doesn't install
`ui/mutation`'s packages, which keep Stryker's advisories out of its audit, and
`mutate.test.ts` stands a stub in for Stryker for the same reason. The test pins the exact
value: a higher one would let a hang take longer to fail.

## D3. Stryker's runs set no vitest time limit, and a kill by one is no verdict (O1)

`ui/mutation/vitest.config.ts` sets `testTimeout` and `hookTimeout` to 0, which vitest 5.1.2
reads as none (`withTimeout` in its runner), so on a busy machine a slow test runs on until
Stryker's time limit, at least two minutes, ends the run as Timeout. `make -C ui check` keeps
vitest's 5 s and 10 s: it reads `ui/vite.config.ts`. A test can still pass its own time limit,
which overrides the config, so `mutate.ts` also counts as no verdict a kill whose reason starts
`Test timed out in` or `Hook timed out in`: what vitest's `makeTimeoutError` writes, and what
Stryker's vitest runner reports as the reason (the first failed test's first error). The check
alone would fail every busy run that reaches a test's 5 s, as mutant 410's did; the config alone
would miss a test's own limit. An asynchronous hang that vitest used to kill at 5 s now ends at
Stryker's limit, as Timeout, which the standard wants of a hang.

## D4. Stryker runs only src's tests (O3)

`ui/mutation/vitest.config.ts` includes only `src`'s tests, vitest's own pattern under `src/`,
the only ones `targets.ts` counts as cover. On 8debd32, under the reproduction's 16 busy loops,
mutant 410 still timed out at its two-minute limit, twice (135.3 s at loads of 16 to 49, 137.4
s at 50 to 88): each whole-suite run, 81 of the 497 mutants, also ran the tests outside `src`,
two vite builds in `beforeAll` and 29 tests in `mutate.test.ts` that spawn git and node, on
nine runners at once here. None of those tests imports `src` (`build.test.ts` and
`preview.test.ts` bundle it from disk without running it), so none can kill one of its mutants,
and in four full reports on 8debd32 no Killed mutant had only killers outside `src`. A test pins
the set. None pins that `make -C ui check` still runs every test: one outside `src` stops running
under a narrowing to `src`, and one reading vitest's config misses `ui/package.json`'s command
line (review rounds 1 and 2, F1 and F3). The check's log shows it instead: 19 files and 237
tests on da2378f. Weighed: a larger `timeoutMS`, for which no run gives a value, and which would
delay every hang.

## O1. Orchestrator ruling, not the owner's

**air-0if is in air-cpr's scope. Fix it on this branch.**

- Why: air-cpr's criteria say to loosen no gate. Before this branch, a whole-suite run on a busy machine usually ended at Stryker's limit as Timeout, which fails the run. With the two-minute floor it now runs long enough for vitest's 5 s testTimeout to end it as Killed, which passes. That trades a failure that fails safe for a pass that might hide a survivor, so the floor alone loosens the gate (`20261216T200925Z-implementer-ui-mutate-fixed-8d3c302.log`, mutant 410).
- What must hold: in `make -C ui mutate`, no mutant is counted Killed because a test or hook ran out of time. Either only Stryker's limit can end a slow run, or a Killed mutant whose only reason is a vitest test or hook timeout counts as no verdict and fails the run, as a Timeout does. Fail safe where the two meet: if you raise vitest's timeouts in `ui/mutation/vitest.config.ts` (mutation runs only, never `make -C ui check`), keep or add the no-verdict check unless you show no test can reach its timeout before Stryker's limit does. Log the choice in `decisions/air-cpr.md`.
- Show it: under the same artificial load, a hand-made mutant that no assertion catches but that slows one test past the old 5 s is not counted Killed. Give its log in `files/`.
- Pin the timeouts you set with a test, as the floor is pinned, and read vitest's and Stryker's current docs, or the installed source, before you rely on how they report a timeout.
- air-0if: I'm closing it as folded into air-cpr. Name it in your handover.

Copy this into `decisions/air-cpr.md`, credited to the orchestrator, in your next commit.

## O2. Orchestrator ruling, not the owner's

**Stop waiting for an idle Mac. Hand over with the rounds you have.**

- The comparison script has waited since 2026-12-17T01:17Z for a 1-minute load under 8 before round 4's after-run. Other projects have held the load at 20 to 30 since, and nothing says it will fall. Stop the script and anything it started, by pid, and leave the worktree clean on the branch.
- The bead's criterion, no more than 20% longer on an idle machine, was the orchestrator's, copied from air-ctn. This Mac has no idle hours to give, so the clean-machine comparison moves to GitHub Actions. The merge candidate's run times `make -C ui mutate` on a runner no other project shares. Compare it with that step on `master`'s last candidate runs, 49879738935 and 49878532678. The merge queue gives the step's time in its report, and I check it after the merge. If it is more than 20% longer, I file a bead, as `docs/orchestration.md` says for a check only GitHub can run.
- In the handover, give the local rounds as they are, before and after, with their exits, times and loads, including round 4's before-run. Say plainly that they are too noisy to settle the 20%, and why.

Copy this into `decisions/air-cpr.md` with O1, credited to the orchestrator.

## O3. Orchestrator ruling, not the owner's

**air-sqz is in air-cpr's scope. Stryker's runs take only `ui/src`'s tests.**

- Why: on 8debd32, under the reproduction's own load, mutant 410 still times out at its two-minute limit (`files/20261217T045917Z-…-loaded2-8debd32.log`, 135.3 s at load 16 to 49). So the floor alone doesn't meet criterion 2. The cause is air-sqz: every whole-suite mutant also runs the tests outside `src`, with their vite builds and git and node spawns, nine runners at once. A larger floor would only guess at a number no run supports, and it would delay every real hang. Both changes touch `ui/mutation/vitest.config.ts`, so they can't be two beads at once.
- The change: `ui/mutation/vitest.config.ts` includes only `src`'s tests, pinned by `mutation/vitest.config.test.ts` in place of "keep the rest". `make -C ui check` still runs every test, `ui/mutation/`'s own included. Show that it does.
- Why it fails safe: dropping a test from Stryker's runs can only turn a kill into a survivor, and a survivor fails the run. It can't hide one. Still, check before you rely on it. Name any mutant that only a test outside `src` killed (compare a run's report before and after), and give it a test in `src`. Don't accept it as a survivor.
- Show it:
  - the reproduction's loaded run, with the same 16 busy loops, has no Timeout;
  - a full `make -C ui mutate` passes, with no new survivor;
  - O1's demos still hold: a slow mutant no assertion catches survives, and a hang times out.
  Logs go in `files/`.
- The 20% timing stays with the Actions run, as O2 says.
- air-sqz: I'm closing it as folded in. Name it in your handover.

Copy this into `decisions/air-cpr.md` with O1 and O2, credited to the orchestrator.

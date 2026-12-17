# air-b6v — make -C ui check fails on a busy machine when a test that spawns processes passes vitest's 5 s

## D1. No spawn moves in process

Each test's process is what it tests. CI runs `node browsers.ts`, so the install test runs it
too: called in process, it would pass with a `browsers.ts` that node can't run. `mutate.ts` is
a script that spawns git and Stryker. Called in process, each test would still spawn git and the
stand-in, and `mutate.ts` would need rewriting around `process.exit` and its working directory.
`strykerLeftovers` lists files with git. air-cpr could move its listing in process because
`npx vitest list` was only how its test read vitest's config, not what the test was about.

## D2. Every limit is a minute

The longest measured times were 37 s for a `mutate.test.ts` test, 31 s for `browsers.test.ts`,
11 s for a build, and 6 s for a dev server. All were measured beside 16 busy loops, at loads of
25 to 120. The same work ran 2.6 times as long from one run to the next at about the same load:
14 s, 37 s and 14 s across three runs at 25 to 67. So a bound fitted to each test's own longest
time would be a guess. A minute is above every time measured and stays within O1's cap, and it
is air-zdp's figure. The synchronous tests can't hang any longer than before: vitest's timer
can't fire during `execFileSync` or `spawnSync`, so a hung process hangs at 5 s as at a minute.
An asynchronous one fails a hang at the minute, as the hang demos show. Weighed:

- **A bound for each kind of work,** like 15 s for a dev server: it fails a hang sooner, but
  the swings above would fail it on a busy run.
- **Two minutes for the synchronous tests,** which costs no hang detection: no time measured
  needs it, and O1 caps bounds at a minute.

## D3. The limit sits on each test or hook

It's passed as the test's or hook's own timeout. A file that bounds several tests names it
once, with its reason (`spawnLimit` in `mutate.test.ts` and `leftovers.test.ts`,
`devServerLimit` in `vite.config.test.ts`). `vi.setConfig({ testTimeout })` would be one line
a file, but it's the setting the bead rules out, narrowed to the file. It would also bound any
later test there, whether or not it spawns. The limits aren't shared from one module, because
each one's reason is the time of its own work.

## D4. Tests left at vitest's limits

No other test in `make -C ui check` took past 3.1 s in a loaded run. `src`'s slowest took 3.0 s
(`ApiStatus.test.tsx`, in the run where `mutate.test.ts` took 37 s), `vite.config.test.ts`'s two
`resolveConfig` tests 1.9 s, and `failure-report.test.ts` 1.3 s. `build.test.ts` and
`preview.test.ts` read the built files in milliseconds once their hooks have built them. `src`'s
tests also run under Stryker, whose config gives them no limit (air-cpr D3). A limit of their own
would override that, so one of them that a busy machine slows past 5 s is a bead of its own.

## O1. Orchestrator ruling, not the owner's

**Finding 1 is in air-b6v's scope; air-js5 stays its own bead. Criterion 3 is judged on the vitest stage.**

1. **Fold in the slow tests that spawn nothing**, meaning the vite builds in `build.test.ts` and `preview.test.ts`, the dev-server tests in `vite.config.test.ts`, and `mutation/vitest.config.test.ts`. They have the same cause and the same kind of fix, in the same stage. One bead keeps their limits consistent. The terms:
   - Each limit sits on the test or hook it bounds, with its reason beside it, from what that work was measured to take under load. No global `testTimeout` or `hookTimeout` change for `make -C ui check`, no retry, and no skip.
   - Your correction is right: for these asynchronous tests a larger limit delays a hang's failure to the bound. So for each of them, show by hand that a hung build, server or listing still fails, and how long it takes. Keep every bound at a minute or under unless a measurement says otherwise, and say which.
   - For the synchronous spawning tests, say in the code that vitest's timer can't interrupt them, so the limit only fails a test that finished late.
2. **Criterion 3:** five loaded runs in a row of the vitest stage as `make -C ui check` runs it, under 16 busy loops started and stopped by pid. Give the loads as they were, even above the bead's 25 to 30: the other projects set the floor, not you. Give the whole `make -C ui check` runs as they come, with any e2e failure set down to air-js5. Don't rerun to get a clean five.
3. **air-js5** stays separate. It is Playwright's limits in `e2e/`, a different stage and different files, and its reproduction would skew yours if run alongside. It goes after this bead lands.

## O2. Orchestrator ruling, not the owner's

**The reviewer's own `make check` and `make -C ui check` are the runs the verdict rests on.**

- Run both from a clean state, as your brief says. If they pass, they are the checks.
- If `make -C ui check` fails only in its e2e stage on Playwright's limits, record it in your round as outside the change, with the log in `files/`, and tell `air-mayor`. That stage is air-js5's, and this branch changes nothing in `e2e/`. Any failure in the vitest stage is a finding as usual.
- Criterion 6 (within 20% on an idle-ish machine) can't be settled here; the handover says why. As for air-cpr, the clean-machine time comes from the merge candidate's Actions run of `make -C ui check`, compared with master's. Judge the rest.
- The merge candidate's Actions run is still the gate that must pass on its own (J5).

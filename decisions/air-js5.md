# air-js5 — make -C ui check's e2e tests fail on a busy machine when software WebGL passes their waits to draw

## D1. Two browsers at a time

Playwright's default is a worker for every two cores, five on this Mac. The Mac is already busier
than its ten cores before the stage starts, so five browsers draw no more in all than two: each
draw only takes longer. Measured on fce8ae0 with the limits raised by hand
(`20261217T152556Z-implementer-e2e-measured-fce8ae0.log`):

- beside 16 busy loops, five workers drew a map in up to 37.5 s and ran a test in up to 78 s,
  and the stage took 149 to 269 s, over three runs at loads of 41 to 102. Two drew in up to
  13.8 s and ran a test in up to 25 s, and the stage took 221 s, in one run at 30 to 40;
- with no load of mine, at 16 to 39, five took 72 and 80 s and two 60 and 80 s, alternating. A
  test took up to 32 s with five, past Playwright's 30 s, and 12 s with two.

As it ships, with two workers and D2's and D3's limits, two more runs beside 16 busy loops, at loads
of 33 to 57, drew in up to 15.4 s and ran a test in up to 39 s, and the stage took 223 and 112 s
(`20261217T161710Z-implementer-e2e-measured-4eecf5c.log`). In the five runs of `make -C ui check`
beside them, at 26 to 135, it took 1.5 to 4.3 minutes, though the fifth ran its last ~23 s without
the loops, whose alarm had ended them (review round 1, F2). GitHub's runner has four cores and runs
two already, so the merge check doesn't change.

Later runs as it ships took longer, at higher loads. The reviewer's five, beside 16 busy loops at
36 to 97, drew in up to 30.0 s and ran a test in up to 57.8 s
(`20261217T171621Z-reviewer-e2e-loaded16-83da604.log`). Fifteen on 7bef982, beside 16 busy loops
and, in every one, other projects' browser suites, at 32 to 170, drew in up to 48.5 s and ran a
test in up to 123 s, its teardown included, and the stage took 3.0 to 10.5 minutes. One draw ran
past its minute and one test past its two (D6,
`20261217T203341Z-implementer-e2e-loaded16-7bef982.log`).
`playwright.config.test.ts` pins the number, as air-cpr pins Stryker's floor. Weighed:

- **Fewer workers only when the Mac is busy:** a count chosen from the load at the start is a
  guess at a threshold, the load changes during the stage, and two cost nothing on a quieter Mac.
- **One worker:** not measured. Two already finish in about the time five do.
- **Less to draw,** like a smaller device scale for the phone project: the tests would then draw
  a screen no Pixel 7 has.

## D2. A map gets a minute to draw

The three waits for a map to draw, in `e2e/app.ts`, `e2e/preview.ts` and `a map is busy until it has
drawn`, each gave 20 s with the same comment. That's the third copy, so they share `drawLimit` and
its reason. A minute held every draw measured but two: 37.5 s with five workers at loads up to 102,
and up to 48.5 s with two. The two came beside other projects' browser suites at their heaviest: one
in run 2 on 0cb24e5, at loads of 60 to 90, and 61.5 s in run 10 on 7bef982, at up to 170 (D1, D6).
Two workers take the stage's own load off the Mac, but other projects hold it at 15 to 70, and at
162 in one of air-b6v's runs, and a draw takes longer as the load rises. A minute is also what
air-b6v and air-zdp gave their waits. The wait asserts that the map draws, not how fast (air-ylh.2
D17), so a map that never draws still fails it, now at a minute. That costs time only when the map
is broken: each of the 29 tests that draw then fails in 60 to 66 s, and the stage in 16 minutes with
two workers, where master failed each test at 20 s
(`20261217T163417Z-implementer-ui-never-draws-4eecf5c.log`). Weighed: Playwright's `maxFailures`, to
end the stage after the first few, which would hide how many tests a change breaks.

## D3. A test gets two minutes

A test opens the map up to three times, with screenshots after each. With five workers beside 16
busy loops, at loads up to 102, the longest took 78 s, one that opens the map once took 62 s, and 21
of the 32 passed 30 s at least once. With two workers the longest took 39 s at loads up to 57,
57.8 s at up to 97, and 123 s with its teardown, which Playwright limits apart, beside other
projects' browser suites at up to 170 (D1). Two minutes held every test measured with two workers
but six, all cut there beside those suites: five in run 2 on 0cb24e5 and one in run 3 on 7bef982
(D6). It sits in the config because every test but three draws a map, so any of them can pass 30 s
on a busy Mac. `playwright.config.test.ts` pins it. Playwright gives the same limit to the worker's
browser as it starts. A test that waits on something that never comes now fails at two minutes, not
30 s, unless the wait has its own limit, as a draw's does (D2). Weighed:

- **Three times `drawLimit`,** room for three draws of a full minute each: six tests measured ran
  out of two minutes, all beside other projects' browser suites (D6), and it would delay every
  hang outside a draw to three minutes.
- **Each open adding `drawLimit` to its own test's limit,** through `testInfo.setTimeout`: the
  page loads and screenshots slow down with the draws, so the rest of each test would still
  need a limit of its own.

## D4. The bake-off page gets `drawLimit` to make its maps (review round 1, F1)

`preview/main.ts` makes its maps only once it has fetched the sample answer, in a top-level
await that the load event doesn't wait for. So two waits for the maps to be made kept
Playwright's 5 s, and a busy Mac slowed the fetch past it: `untilDrawn`'s wait for the first
map, in the reviewer's loaded run 2, and `a map is busy until it has drawn`'s wait for a busy
map, in air-b6v's loaded runs. Both now take `drawLimit`, which now bounds making a map as well
as drawing it. The app's one wait already covers both, since its map region is there from the
start. The bake-off page draws each map as soon as it makes it, so a fetch that a busy Mac slows
slows both. With the maps made 7 s late by hand, both waits fail at 5.0 s on 83da604, and pass
in 7.5 and 9.9 s with `drawLimit`.

## D5. Every wait on what a page draws gets `drawLimit` (O2)

O2 had the third 5 s wait, `with no #name`'s poll that the canvas covers the map, join D4, and
every wait left on Playwright's 5 s bounded the same way if what it waits for waits on a draw or
on the page's start. What a page draws after each step was counted in WebGL draw calls, in the 3 s
after it: a tap on the app's map redraws the map, 65 calls against the 80 that first drew it, at
the centre and at the corner alike. A tap on Close, a scroll, and a tap on the bake-off page's link
draw nothing. Playwright answers `toBeInViewport` from an IntersectionObserver, which reports only
at the page's next frame. Every other assertion it retries by asking the page on a timer.

`drawLimit` now bounds as well:

- **The poll that the canvas covers the map,** in `with no #name`: MapLibre sizes its canvas as it
  draws, and draws a variant's maps again as the variant shows.
- **What a tap on the app's map shows or puts away:** both `tapping an airspace` tests, `tapping
  where airspaces overlap`, `tapping where there is no airspace`, and the details screen of
  `… stay in sight above the map`. The tap redraws the map.
- **Both `toBeInViewport` waits,** in `… stay in sight above the map` and `the sample-data warning
  shows once`: a frame waits on the page's draws. Screenshots, which wait for a frame too, took up
  to 31.7 s beside other projects' browser suites.

With what each waits for made 7 s late by hand, each failed at 5.0 to 5.1 s on 0cb24e5 and
passes in 5.5 to 7.7 s with `drawLimit`. The rest stay on 5 s, as nothing is drawn between what
they wait for and their first look:

- **The covers' text,** in the app's stale, out-of-coverage and out-of-reach tests, both
  `without-webgl` tests, and the bake-off page's `covers the whole map` and `without MapLibre`:
  the app renders the cover with the answer, before it marks the map drawn, or as it marks the map
  undrawable. The bake-off page adds each cover as it makes its map. The wait for a draw before
  each has settled it.
- **The bake-off page's warning, once:** it is in `index.html`, there by the load event that
  `goto` waits for.
- **The variant its link shows,** in `with no #name`'s first poll and the warning test's
  `toBeVisible`: `:target` shows it as the address changes, and the tap draws nothing.
- **The details put away by Close:** the tap on Close draws nothing, and Playwright taps it only
  once it has stood still over two frames, which gives the map tap's redraw its frame first.

Weighed: Playwright's assertion limit raised in the config for every wait, as the scope file's
option 2 had it, which O2 didn't take. A wait on DOM alone would then fail a minute late, not
5 s.

## D6. What the bounds can't hold (O2)

The stage can still fail while other projects' browser suites run beside it: in run 2 on 0cb24e5,
with about 83 of their Playwright processes, the median test took 45 s, five tests ran out of their
two minutes, and one draw out of its minute. In the 15 runs on 7bef982 beside 16 busy loops, every
one had such a suite beside it, and 13 passed. Run 3 cut a test at its two minutes, during a
screenshot, at loads up to 95, and run 10 a draw at its minute, at up to 170. None failed on a 5 s
wait (O3). Fewer workers and longer waits, this bead's levers, can't make room the rest of the Mac
takes. A smaller device scale for the phone tests and a lock that browser suites share across this
Mac's projects aren't taken here: the first changes what the tests emulate, and the orchestrator
brings the second to the owner, since it reaches outside air.

## O1. Orchestrator ruling, not the owner's

**The reviewer's own `make check` and `make -C ui check` are the runs the verdict rests on, as for air-b6v (its O2).**

- Run both from a clean state, as your brief says. Give the load beside each, and don't wait for an idle machine.
- Criterion 6 (the Actions run's e2e time beside master's) comes from the merge candidate's run. The merge queue reports it.
- D2's cost, judged by the reviewer: a map that never draws now fails the e2e stage in about 16 minutes where master took about 2. The check job's limit on GitHub is 30 minutes (`.github/workflows/check.yml`, `timeout-minutes: 30`). Say whether a broken map would still fail that run on its tests rather than on the job's limit, and on what you base it. A finding if not.

## O2. Orchestrator ruling, not the owner's

**Option 1. The bounds stay; the third wait joins F1's fix; criterion 3 is judged on runs that other projects' browser suites don't share.**

1. **Bounds:** a draw keeps its minute and a test its two minutes. They aren't raised, for O1's cap and because a longer bound delays every real failure.
2. **Waits:** bound the `expect.poll` in `with no #name …` by `drawLimit`, as part of F1's fix. Then go through every wait left in `e2e/` on Playwright's 5 s default. Bound each one whose subject waits on a draw or on the page's own start the same way, and list the rest with why each is quick. The reviewer checks that list.
3. **Criterion 3:** five runs in a row, beside 16 busy loops, that run without other projects' browser suites.
   - Before the first run, write down how you detect one: which processes, how often you sample, and how you tell them from this run's own. A run with any of them beside it counts neither way. Keep it in the log with all its results.
   - Exception: a failure on a 5 s wait counts against the criterion in any run. That is this bead's bug.
   - Don't wait for an idle machine. Other projects' load that isn't a browser suite stays in.
   - For each run give: the load over it, the median and longest test, the longest draw, and the count of other projects' browser processes.
   - If five such runs haven't come within three hours of starting, stop by pid and report what you have.
4. **Record the residual** in `decisions/air-js5.md`: the stage can still fail when other projects' browser suites run beside it. The bead's levers can't fix that. Options 3 (device scale) and 4 (a lock shared across this Mac's projects) are not taken here; the orchestrator brings option 4 to the owner, since it reaches outside air.
5. **F2** stands as fixed, as the scope file describes it.

## O3. Orchestrator ruling, not the owner's

**Stop the loaded runs now. Criterion 3 is judged on the record you already have.**

Why: in the 15 runs logged so far in your scratch `five3.log`, every run had another project's browser suite beside it, mostly in every sample. So O2's qualifying run hasn't come, and on today's evidence it won't come before the three hours are out. Meanwhile, 16 busy loops have run for about 2.5 hours on a Mac other projects share.

1. **Stopping:** let the run in progress finish or stop it, then stop the loops by pid and show that none are left.
2. **What goes in the round 1 answer:** copy the run log to `files/`, with paths written as `<worktree>` and `<scratch>`. For each run give:
   - its result;
   - the load over it;
   - the median and longest test;
   - the longest draw;
   - the count of other projects' browser processes.

   Name what each failing test failed on. By the log:
   - run 3 cut a test at the two-minute limit, at loads up to 95;
   - run 10 failed one draw at its minute, at loads up to 170;
   - no run failed on a 5 s wait.
3. **The test:** criterion 3 holds if no run failed on a 5 s wait, and every failure was on the minute for a draw or the two minutes for a test while another project's browser suite ran beside it. That is the residual O2 records. Beside 16 loops and those suites, the record shows 13 of 15 passing, with two unbroken runs of passes, runs 4 to 9 and 11 to 15. Report it as it is, and the reviewer judges it.
4. Everything else in O2 stands.

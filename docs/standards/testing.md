# Testing

Go's rules, except UI Tests at the end, which says which of them bind `ui/` and what
replaces the rest.

## Names

A test's name is its specification: the behavior, in `MixedCaps`, not the function it
calls. Subtest names are plain sentences.

- **Good:** `TestAnswersUnavailableWhenTheSourceIsStale`,
  `t.Run("a ring whose last position differs from its first is rejected", …)`
- **Bad:** `TestValidate`, `TestHandler_Success`, `TestSearch2`

## Shape

- **One behavior per test.** Several assertions are fine when they all check it.
- **A table is one behavior over several inputs.** Name every case as a specification,
  and keep branches out of the loop; a case that needs one is another behavior. One row,
  or two small cases with little setup, are plain tests. Validation is where tables pay:
  one table of geometry that must be rejected, another of geometry that must be accepted.
- **Share setup through builder functions** that register their own teardown with
  `t.Cleanup`. If a test can't be read without opening three builders, inline some.
- **Use a `testify/suite` when tests share expensive setup and teardown**, like a
  migrated database schema. `SetupSuite` builds only what no test changes, `SetupTest`
  rebuilds the rest, and assertions go through `s.Require()`.
- **Keep tests independent.** None relies on another's state or order, and none writes
  to a package-level variable.
- **Keep each test to a few milliseconds**, most under 10 ms. A slower one is a signal:
  either the test is slow or, worse, the code it tests is.
- **Test a size limit by lowering it,** not by building an input that big.
- **Test against a real PostGIS.** `postgistest.NewDatabase` gives a test a migrated database
  of its own, on the server `make test-database` starts. A test that can't reach the server
  fails, never skips.
- **Search before you add.** Update the test that already covers a behavior, and delete
  tests for behavior that's gone.

## Black-Box by Default

Test what a caller can see: exported functions, HTTP requests, a source adapter against a
test server. A test that breaks when a refactor keeps the behavior is testing implementation.

Test files use the external test package (`package foo_test`). When a black-box test
can't reach something:

1. Assert the behavior instead; the test rarely needs the identifier.
2. Export it. Under `internal/` and in `package main`, an export promises nothing to
   outsiders; in a package other modules import, prefer step 1.
3. Give it a package of its own, when reaching it takes more than an export.
4. Write a white-box test, as a last resort, and say why in the file.

Don't use `export_test.go`. Name a local for its role, not its package:
`foo := foo.New()` shadows the package for the rest of the function.

## What to Test

- **Cover** domain rules (geometry, vertical limits, time, freshness), validation and
  trust boundaries, and failure modes.
- **Name the bug each test catches.** Before adding a test or a table row, name a change
  to the code that would fail it and no other test. If there isn't one, because the code
  treats the input like another case or never reads what the test varies, leave it out.
- **Prove unknown is never empty.** Every path that can answer "no airspace here" has a
  test showing it answers with an error instead when its source is stale or has never
  loaded, or the query leaves the data's coverage.
- **Test a behavior once, at the layer that owns it.** Don't re-test through a handler
  what the function's own tests already prove.
- **Fuzz every decoder of untrusted input,** source data included. A crash the fuzzer
  finds becomes a regular test.
- **Don't test** the standard library or other libraries, generated code, a thin
  wrapper around an I/O boundary that only delegates to a library, or a `main` that
  only wires tested parts together and exits (air-tq7.3). An unexported helper
  that serves one caller is covered through that caller.

## The Unit Tests Are the Cover

- **Every behavior is driven by a unit test.** No integration run, external suite, or
  manual check is an acceptable sole cover.
- **If removing or altering code fails no unit test,** the code is dead (delete it) or
  a test is missing. The one other reading: code whose need only a nondeterministic
  event shows, such as a garbage collection, which no test could force without a hook in
  production code. It carries a one-line comment saying why, and its reviewer watches it
  matter by hand, with the probe logged in the mailbox (air-tq7.8, D7).
- **Probe only by removing or altering existing code:** disable a check, swap a route,
  break a struct tag the encoder relies on, misspell an enum constant. "No test fails
  if I add X" proves nothing; tests specify what the code does, not all it must never do.
- **A surviving mutant in domain logic is a missing test.** Test coverage is a
  byproduct, never a target.
- **A characterization test for moved code** may pass at once, but only after you've
  watched it fail by breaking the behavior it guards.

## Mutation Testing

A mutant is tested by its own package's tests alone, since they are its cover. One that
lives, or that no test runs, survives and fails the run, and so does one that `ERRORED` or
timed out (`TIMED OUT` or `RUN TIMED OUT`): gremlins reached no verdict on it, and no
verdict is unknown. A test that hangs where it could fail at once must fail fast.
The limit of a mutant is never under two minutes (`timeout-min`), so a quick coverage run
doesn't set one that workers sharing a busy machine miss.
A timeout that isn't a hang is a finding: find its cause and file a bead with the log; never
rerun the mutation run to get it green.

- **`make mutate`** mutates the lines your branch changes since its merge base with
  `origin/master` (`BASE=<ref>` names another), and the whole of each package whose
  tests or `testdata` changed, since a weakened test changes no line of code.
- **`make mutate-all`** mutates everything, at each checkpoint. It catches what
  `make mutate` can't, like a change in one package, a test support package included,
  that lets a mutant in another survive.
- **One run at a time.** Both take the lock `mutation.lock`, in the repository's shared
  git directory, so runs in every worktree take turns. A run that finds it held waits,
  naming the run that holds it. Run gremlins only through them or
  `go run ./cmd/mutationlock`, and leave the file in place: the next run would start
  beside the one holding it.
- **Kill a survivor with a test.** Outside domain logic, one no test can kill, like an
  equivalent mutant, takes a `//nomutant:<type> <why>` directive on its line, and the
  handover names it.

## Acceptance Tests

Gherkin scenarios are a specification that anyone with some technical background can read
and add to. `behave` runs them over HTTP against a running service, apart from `make check`.

- **A scenario makes a claim a person can check** against a public source or a safety rule
  in `CLAUDE.md`. Its behavior still has a unit test, and the reviewer checks that.
- **Write scenarios declaratively, in the glossary's words.** Routes and JSON belong in
  step definitions, which stay short. Head a scenario file `Ability:`, not `Feature:`.
- **Begin each scenario's name with a permanent id,** `<AREA>-<number>` (`COVERAGE-1`).
  Never renumber or reuse one.
- **Tag `@any-host` a scenario that needs only a host.** Any other scenario needs a target
  the suite starts and feeds from recordings.
- **Never skip, or filter beyond `@any-host`.** A run of zero scenarios fails.
- **A scenario whose behavior isn't built waits in `acceptance/pending`.** It still runs
  and must fail, so a run fails when one passes; the change that makes it pass removes
  its id.
- **A `503` scenario also asserts which source caused it,** so a request with no recording
  can't pass it.
- **Every assertion carries a message a reader can act on:** "R-2508's floor: expected
  20,000 ft MSL, got 18,000 ft MSL".
- **Watch a new scenario or step fail first.**
- **The UI's scenarios** live in `ui/acceptance/`, with a pending list of their own, and
  playwright-bdd runs them in a browser. Their steps use the page as a person would. These
  rules hold for them, except those about HTTP and `@any-host`.

The rest of this standard holds, except that a scenario:

- may repeat a behavior a unit test proves, and may take longer than 10 ms;
- may poll with a bound, but never sleeps without one;
- reads recordings from files, not fixture functions, with dates relative to now;
- reaches the real network only when the operator names a host or runs `make record`;
- isn't bound by rules specific to Go, like testify, `synctest` and package names.

## Fixtures

- **A fixture is a function that returns a fresh value,** never a package-level variable.
- **Give each fixture a role a reader recognizes,** like a stadium TFR or a restricted
  area with a weekday schedule, and name it for that role, not its contents. Keep the
  set small.
- **Build an edge case by changing one field of a fixture,** so the difference is the
  test's subject.
- **Make times relative to now** (a TFR taking effect in an hour), never fixed dates
  that rot.

## Assertions

- **Use testify's `require`**, with the most specific assertion (`require.ErrorIs`,
  `require.Len`, `require.JSONEq`, `require.InDelta`), in `(t, expected, actual)` order.
- **Use `assert` only off the test goroutine**, such as inside an `httptest` handler.
  `require` stops the test, which is only legal on the test's own goroutine.
- **Assert an exact value when the value is the behavior**, and only the shape of a
  generated one, like an ID or an `ETag`.
- **Assert a coordinate or a converted vertical limit within a named tolerance.** The
  tolerance is part of the specification.
- **Assert the message of an error we wrote** with `require.EqualError`, or our part of
  a wrapped one with `require.ErrorContains`. Check an error from elsewhere by identity
  (`require.ErrorIs`, `require.ErrorAs`).
- **An assertion helper calls `t.Helper()` first.**

## Test Doubles

In order of preference:

1. A real in-memory implementation, asserting on the state it ends up in. An in-memory
   store is production code, not test support.
2. A stub: a struct with one function field per method, set in the test.
3. `testify/mock`, only to verify a sequence of calls, with a comment saying why. Its
   string method names break silently on a rename.

Fake the interface the consumer defines, with only the methods it calls. Never
substitute the code under test.

## Time, HTTP and Context

- **Run time-dependent tests in `testing/synctest`.** Where a bubble can't hold real
  I/O, inject a `func() time.Time`. Never sleep outside a bubble, and never assert
  against the wall clock.
- **Never touch the real network.** Play a source with `httptest.NewServer` (closed with
  `t.Cleanup`), test a handler with `httptest.NewRecorder`, and fail a transport with an
  `http.RoundTripper` that returns an error.
- **Inside `t.Cleanup`, use `context.Background()`.** `t.Context()` is already cancelled
  when cleanup runs.
- **Don't call `t.Parallel()` in a test that swaps a process-wide global,** like the
  default logger or the tracer provider.

## HTTP Tests

- **Logic:** call the handler, or better the transport-free function under it, and
  assert the status, the body, and any message we wrote. No router, no server.
- **Wiring:** register the routes and assert which handler each method and path
  resolves to, without running it. A wiring test never asserts a status or a body; those
  belong to the handler's tests.

## Test Support

Look in the packages ending in `test` before writing a helper. Support for package
`foo` goes in `footest`; support many packages share gets a package named for its
subject, still ending in `test`. Nothing only tests use goes in a production package.

`.gremlins.yaml` excludes every path containing `test/` from mutation, so the suffix
matters both ways: a support package without it gets mutated, and a production package
with it escapes mutation testing.

## UI Tests

`ui/`'s unit tests run under vitest, and Playwright drives `ui/e2e`. Every rule above
binds them, except those that are Go's alone: the external test package and
`export_test.go`, `testify` suites, `t.Cleanup`, and `go test -fuzz`. A test's name is a
plain sentence for the behavior, as `test('…')` takes. In place of fuzzing a decoder of
untrusted input, like `airspaceAnswer.ts`, a table of malformed inputs that must be
rejected stands in, with a row for each way the input can be wrong. Render a component and
assert on what a person sees, not on its state.

- **`make -C ui mutate`** mutates, with Stryker, the lines of `ui/src` your branch changes
  since its merge base with `origin/master` (`BASE=<ref>` names another). A change to a
  test, or deleting or moving one, mutates all of `src`, as Go's run does the whole package.
  Stryker keeps only mutants whose whole node lies in a changed range, so an edit inside a
  multi-line expression doesn't mutate the operator joining it.
- **`make -C ui mutate-all`** mutates all of `src`, at each checkpoint.
- **Stryker lives in `ui/mutation/`,** apart from `ui/package.json`, so its audit advisories
  stay out of `make -C ui check`. It rewrites files in place, so a run starts only from a
  clean `ui/` and fails if it isn't clean afterwards; `make -C ui check` fails if anything
  outside `ui/mutation/` holds its instrumentation.
- **A mutant that survives, that no unit test runs, or that gets no verdict** (a timeout,
  a runtime error, a compile error, or a kill by vitest failing a test or hook for its
  time) fails the run. A survivor is a missing test, as in Go. Stryker runs only `src`'s
  tests, so one elsewhere, like a playwright test in `ui/e2e`, is no cover for it. A
  timeout that is a hang means the test must fail fast: never raise the limit. A mutant's
  time limit is never under two minutes (`timeoutMS`), so a quick dry run doesn't set one
  that runners sharing a busy machine miss, and vitest puts none of its own on the tests
  Stryker runs.
- **Kill a survivor with a test.** One no test can kill, an equivalent mutant, you remove by
  rewriting the code so it has none, or elsewhere in a component mark with
  `// Stryker disable next-line <Mutator>: <why>`, never a range. `airspaceAnswer.ts`,
  `MapScreen.tsx`, `AirspaceMap.tsx`, `UnknownAirspace.tsx`, `AirspaceDetails.tsx` and
  `mapStyle.ts`, and any file they come to depend on for what they draw, like
  `initialView.ts`, decide what the map tells about airspace and never take one: there a
  survivor is always a missing test or code to rewrite.
- **The handover lists every mutant Stryker marks Ignored,** with its file, line and
  mutator, each applied by hand with the result. A directive hides every mutant of its
  mutators on its line, so one that kills is a gate loosened.
- **CSS and build settings** are not mutated by Stryker: `docs/standards/ui.md` says how a
  change to one is checked.

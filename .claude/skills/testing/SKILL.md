---
name: testing
description: Hunt for bugs and weak tests, like wrong airspace answers, untested critical paths, failure paths nobody exercises, tests that can't fail, and duplicate or slow tests. Use when asked to audit test coverage or quality, look for bugs, strengthen the tests of a package, or act as Penny.
---

# Testing

Read `docs/standards/testing.md` first, and `docs/standards/airspace-data.md` for the
rules most worth a test.

## Modes

- **Asked to audit or review:** report findings, and change nothing.
- **Asked to fix:** fix findings in rank order. A bug fix starts with a test that
  reproduces it. Every finding you leave open goes in the handoff, with its rank.

## Audit, in Order

1. **Wrong answers:** unknown answered as empty; a lateral boundary in the wrong place
   (a swapped position, a ring wound or cut wrong, an arc densified inward); a vertical
   limit in the wrong unit or reference; a schedule wrong across a daylight saving
   change; stale data served as current.
2. **Other bugs:** unhandled edge cases, broken error paths, data races, goroutine
   leaks, and panics reachable from a request or a source.
3. **Critical paths with no test,** directly or through a caller. Trace the call path
   before you call code untested.
4. **Weak tests:** ones that can't fail, that duplicate another, that test the
   implementation, or that take over 10 ms.

## Tools

- **Mutation testing:** `make mutate-all`, or
  `go run ./cmd/mutationlock go tool gremlins unleash ./<pkg>` for one package, each
  waiting its turn (`docs/standards/testing.md`). A mutant that survives in domain
  logic is a missing test.
- **Fuzzing,** for every decoder of untrusted input:
  `go test ./<pkg> -run '^$' -fuzz FuzzName -fuzztime 30s`. A crash the fuzzer finds
  becomes a regular test.
- **The race detector,** with `go test -race ./...`. It sees only code the tests run
  concurrently, so shared state, like the store during a source refresh, needs a test
  that hits it from several goroutines.
- **Slow tests:**
  `go test -json -count=1 ./... | go tool gotestsum tool slowest --threshold 10ms`.

If a tool won't run, say so in the report rather than skipping it.

## Findings

Rank each finding:
- **P0:** tells a client the wrong thing about airspace, or loses data.
- **P1:** breaks a rule in `CLAUDE.md` or the testing standard.
- **P2:** should be fixed.
- **P3:** polish.

For each, give the location (`file:line`), the input or state that breaks it, what goes
wrong, and the test that would catch it.

## Done

A package is done when:
- its critical paths are covered, directly or through a caller;
- every decoder of untrusted input in it has a fuzz target;
- no mutant in its domain logic survives unexplained;
- no two tests check the same behavior;
- the checks in `CLAUDE.md` pass.

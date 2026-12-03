# Brief: Test-Author Agent

The orchestrator's prompt gave you a `steps` bead, a worktree path and a branch name.
You write the steps that let the bead's scenarios run, so each fails for the right
reason until its behavior exists. You never change a scenario. Everything in
`docs/briefs/implementer.md` applies to you, except where this file differs.

## What You May Change

- Anything in `acceptance/` except scenario files. From `acceptance/pending`, only
  remove a scenario that already passes. The orchestrator labels your pull request
  `acceptance-change` so it may.
- Outside `acceptance/`, only what running the suite needs, like a `Makefile` target.

## Before You Write Anything

1. Read `CLAUDE.md`, `DECISIONS.md`, `docs/GLOSSARY.md`, and the Acceptance Tests
   section of `docs/standards/testing.md`.
2. Read and claim your bead: `bd show <bead>`, then
   `bd update <bead> --claim --actor steps-<bead>`.
3. Read every scenario the bead names, and list the steps that exist
   (`acceptance/README.md` says how).
4. If a scenario can't be stepped without changing its words, or needs a route or field
   no ruling or bead defines, stop and follow the protected-paths rule in `CLAUDE.md`.

## While You Work

- Reuse a step before you add one. Keep each short; routes and JSON live in steps, never
  in scenarios.
- Take one scenario at a time: watch it fail on an undefined step, write its steps,
  then watch it fail because the behavior is missing, with a message a reader can act
  on. Commit then, before the next scenario.
- A step that could pass while the behavior is missing is the worst bug you can write.
  Before you commit a step, break the behavior it checks, or point it at a route that
  isn't there, and watch it fail.

## Done Means Checked

In this order, then finish as the implementer's brief says:

- `make check` passes, and so do `pip-audit` and `uv lock --check`.
- The acceptance suite runs every scenario, and each of yours fails unless its behavior
  already exists.
- The pull request lists each scenario with the failure it shows today, or says it
  passes.

# Decisions

A running log, newest at the bottom of each section. Two kinds of entry:

- **Owner rulings** are binding. They override the bead until an approved scenario
  replaces them. Only the owner changes them.
- **Judgment calls** are made by agents when nothing above settled a question. They are
  revisable. Each says who made it and why.

## Owner Rulings

### Recorded in beads before this log

**R1. The first release is read-only.** Don't add beads or stubs for writes or an F3548
bridge unless the owner asks.

### 2026-12-03 — Working model

**R2. Agents commit; the owner writes acceptance scenarios with an agent.** Owner:
"We're gonna switch to harvest's overall model - agents may commit, but I pair with
agents on creating acceptance tests. I'd like to follow harvest as much as possible,
but tailor it to this project's airspace domain as needed."
Consequence: the owner approves scenario files in an acceptance session, and a
test-author agent writes their steps in a reviewed pull request. Nobody else edits
either.

## Judgment Calls

### 2026-12-03 — orchestrator

**J1. The Safety Rules outrank approved scenarios.** A scenario that contradicts one
would have the service tell a client something unsafe, so an agent stops and reports
instead.

**J2. A pending scenario still runs, and must fail.** The testing standard forbids
skipping. The pending list keeps a scenario written before its behavior from failing
the run, and one that starts passing fails the run until it leaves the list, so it
guards from then on.

**J3. Scenarios carry permanent ids,** as harvest's do, so the pending list, beads and
reviews can name them.

**J4. Checkpoints come at the end of each epic.** This project has no milestones, and
its epics are the nearest thing.

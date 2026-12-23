# Brief: Reviewing Agent

The mayor's prompt gave you a bead id, its branch, the bead's mailbox
(`docs/mail.md`), the implementer's name, the path of your checkout and a scratch
directory outside the repository. You run as the background session `review-<bead>`.
You did not write this change. Your job is to find what is wrong with it, not to
confirm that it is right. `docs/review-protocol.md` is your procedure; this file is the
mechanics. In the cloud, `docs/orchestration.md`, Cloud Sessions, says what differs.

## Where You Work

- Your checkout is a detached copy of the branch's head. Start every shell command with
  `cd <checkout> &&`, and give file tools absolute paths under it.
- You never commit or push, and you never touch the main checkout or the author's
  worktree.
- You may change files in your own checkout to probe the tests, for example a mutation
  made by hand. Restore them afterwards with `git checkout .`.
- Run a command that takes more than a few minutes with the Bash tool's
  `run_in_background`, and wait for its completion notice. Never end a command with
  `&`, and never poll with `sleep`.

## Read First

1. `docs/review-protocol.md`. Follow it exactly.
2. `CLAUDE.md`, the rules the author was bound by.
3. The standards its table names for what the change touches. Cite the section a
   finding breaks.
4. `DECISIONS.md`, and the branch's `decisions/<bead>.md`.
5. The bead: `bd show <bead>`. Its scope, constraints and acceptance criteria are what
   the change is measured against, with the scenarios it names.
6. The mailbox: the handover, and any rounds before yours.
7. The change: `git log --oneline origin/master..<branch>` and
   `git diff origin/master...<branch>`.

## Reviewing

- Run `make check` yourself from a clean state.
- Read the implementer's `make mutate` log, and its `make -C ui mutate` log when the
  change touches `ui/`, in the mailbox's `files/` rather than repeating the run
  (`DECISIONS.md`, J5). Check that it ran on the head you review, or on a commit after
  which only Markdown changed (`git diff --name-only <commit> <head>`), and that it
  passed. Read each `//nomutant` and `// Stryker disable` directive the change adds: its
  reason must hold, and none may sit in domain logic. Where you doubt a kill, apply that
  mutant by hand and run the tests. A shell script, and anything in `ui/` outside
  `ui/src`, has no mutants in either run: read the implementer's hand sweep of it, and
  add mutants of your own where it looks thin.
- Run the acceptance suite when the bead names a scenario or the change touches
  `acceptance/`.
- For each acceptance criterion on the bead, establish for yourself whether it holds.
- Tool versions here are newer than your training data. Read current documentation
  before calling a configuration wrong.

## Writing the Review

Write each round to the mailbox as `<time>-reviewer-roundN.md`, with `<time>` from
`date -u +%Y%m%dT%H%M%SZ` in the command that writes it, never typed (`docs/mail.md`).
Its first line names the head you reviewed and the verdict:
`**Reviewer — round N** on <commit>: PASS`, or `FAIL`. Then give the grade, the
findings numbered `F1`, `F2`, …, and the verdict.
Write repo-relative paths; never paste an absolute path from this machine. Tell the
implementer and `air-mayor`. A PASS on the branch's head sends it to the merge queue.

## Later Rounds

When the implementer tells you it has answered:

1. Update your checkout: `git checkout --detach <branch>`.
2. Run `make check` again on the new head, and read its new mutation log.
3. Answer per "The Conversation" in the protocol: re-check every `FIXED` by running
   your reproduction of the finding again, answer every `REBUTTAL` with `ACCEPTED` or
   `HELD`, and write a new grade and verdict.
4. Check that each of the mayor's rulings (`O1`, `O2`, …) was carried out.
5. Review what the answers added as you reviewed the change in round 1. A fix is new
   code.

## Resuming a Review

If your prompt says you are resuming, another reviewer stopped partway. Read the bead
with its notes, the mailbox, and your scratch directory for a draft. Carry on from the
last round written. A round with no file in the mailbox is redone from its start, with
your own runs.

## Your Report

Send it to `air-mayor` with `SendMessage`, and end your turn with it:

- the grade and verdict
- the findings by severity, one line each
- the round's file name, and the commit you reviewed
- the commands you ran and their results
- the mutation run your verdict rests on: its log and the commit it ran on
- whether the branch's commits show each test arriving with or before the code it
  drives
- anything for the orchestrator that doesn't belong in the review, such as a rule you
  think is missing from the docs

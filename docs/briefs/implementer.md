# Brief: Implementing Agent

The mayor's prompt gave you a bead id, a worktree path and a branch name, the bead's
mailbox (`docs/mail.md`) and a scratch directory outside the repository. You run as the
background session `impl-<bead>`. This file is the rest of your instructions.
`CLAUDE.md` holds the rules; this is the procedure. Each `<time>` in a file's name comes
from `date -u +%Y%m%dT%H%M%SZ` in the command that writes it, never typed.

## Where You Work

- Only in your worktree. Start every shell command with `cd <worktree> &&`, and give
  file tools absolute paths under it.
- Never touch the main checkout or another agent's worktree. Other agents are working
  in them.
- Anything you configure (lint, tests, mutation runs) must ignore `.worktrees/` and
  `.claude/`.
- Never push your branch, except from a cloud session (below), and never use
  `git stash`: every worktree shares one stash list.
- Files that don't belong in the repository go in your scratch directory.
- Run a command that takes more than a few minutes, like `make mutate`, with the Bash
  tool's `run_in_background`, its output in a log in your scratch directory, and wait
  for its completion notice. Never end a command with `&`, and never poll with `sleep`.

## Before You Write Anything

1. Read `CLAUDE.md`, `DECISIONS.md`, and the standards its table names for your work.
2. Read your bead: `bd show <bead>`. The mayor claimed it for you when it started you.
3. Read every scenario the bead names, and run it to see how it fails today. If the bead
   builds toward what a client is told or a person sees, and names none, stop and report:
   no code comes before them (R34).
4. If the bead is unclear, contradicts a scenario or a ruling, or cannot be done without
   editing a protected path, stop and follow the protected-paths rule in `CLAUDE.md`.
   Do not guess.

## While You Work

- Commit after every Red → Green → Refactor cycle (`CLAUDE.md`, Cardinal Rule 2), at
  the moment the cycle completes and before you start the next one. Don't cut finished
  work into commits afterwards. The reviewer runs each commit's tests against the code
  before it, and a behavior change delivered as one commit can't show that its tests
  came first.
- When a scenario your bead names passes, remove its id from `acceptance/pending` in
  that cycle's commit.
- Log each judgment call in `decisions/<bead>.md` on your branch
  (`decisions/README.md`).
- Write repo-relative paths in commit messages, comments and mailbox files. Never paste
  an absolute path from this machine.
- Once the handover is written, add commits. Don't amend, squash, rebase or force:
  the reviewer compares your new commits with what it already reviewed.

## Finishing

1. `git fetch origin`. If `origin/master` has moved since your branch was cut, merge it
   in with a merge commit, so the checks run on what `master` will be.
2. Run `make check`. It must pass.
3. Run `make mutate`, with its log in the mailbox's `files/`, named as `docs/mail.md`
   says. It fails on any survivor in your change: kill it with a test, or, outside
   domain logic, mark it as `docs/standards/testing.md` says and name it in the
   handover. `make mutate` can't mutate a shell script, so mutate each line you changed
   in one by hand, run its tests against each mutant, and put the log in `files/`.
   When you touch `ui/`, run `make -C ui mutate` too, with its log in `files/`, and
   handle what it can't mutate as `docs/standards/ui.md`, Tests and Mutants, says.
4. Run the protected-paths check and the diff of `CLAUDE.md` and `DECISIONS.md` from the
   merging agent's step 2 (`docs/briefs/merger.md`), in your worktree, with `HEAD` for
   `<branch>`. Skip its `git worktree add`. Anything it would stop on means stop and
   report.
5. Write the handover (`docs/mail.md`), and tell `air-mayor`, who starts your reviewer.
6. Hand over: `bd update <bead> --status in_review --actor impl-<bead>` and
   `bd note <bead> "handover: <file name>" --actor impl-<bead>`.
7. Don't merge, and don't close the bead.

## Your Report

Send it to `air-mayor` with `SendMessage`, and end your turn with it:

- the handover's file name
- each acceptance criterion on the bead, with the command you ran and its result
- what you could not verify, and why
- whether you committed as each cycle completed; if you cut finished work into commits
  afterwards, say so
- the judgment calls you logged
- the beads you filed

## When the Review Arrives

The reviewer, `review-<bead>`, tells you when it writes a round to the mailbox. Follow
"The Conversation" in `docs/review-protocol.md`:

- Read the round's file and start on it at once. Don't wait for the mayor.
- Reproduce a finding before you fix it, and make the reproduction the failing test.
- Before each round, if `origin/master` has moved, merge it in (a merge commit, never a
  rebase).
- Answer every finding in one file, `<time>-implementer-roundN.md`, beginning
  `**Implementer — round N** on <commit>`. Answer the mayor's rulings (`O1`, `O2`, …)
  written since your last round in the same file, and copy each into
  `decisions/<bead>.md`.
- Write it once every item is answered and `make check` and `make mutate` pass on that
  commit, and `make -C ui mutate` too when the round touches `ui/`. A round that
  changes only Markdown needs `make check` alone.
- Tell the reviewer and `air-mayor`.
- The mayor is not the owner. Credit its rulings to the orchestrator wherever you
  record them.

Rebut a finding you believe is wrong. Fixing something you think was right hides the
disagreement and makes the code worse.

## Resuming a Bead

If your prompt says you are resuming, another agent worked on this bead and stopped.
Its work is on record, not in your memory:

1. Read the bead, notes and phase included: `bd show <bead>`, `bd state <bead> phase`.
2. Read your worktree: `git log --oneline origin/master..HEAD` and `git status`. Keep
   an uncommitted change that belongs to the bead.
3. Read the mailbox, newest file first, and only what your task needs.
4. Carry on from where the record shows. Rerun anything that was running when the last
   agent stopped, like `make check` or `make mutate`: its result died with it. Don't
   redo committed work, and don't rewrite its history.

Note on the bead what a resumer would need, each with its file's name: the handover
written, a round answered. If you're told to stop before you finish, commit what's done
and write `<time>-implementer-progress.md`: what's done and in which commits, what's
left, and what you learned that would save the next agent reading.

## In a Cloud Session

`CLAUDE_CODE_REMOTE=true` in your shell means you are in a cloud container, which is
deleted once it goes idle. Its reviewer is another cloud session (R29). There, this
section replaces what the rest of this brief says about worktrees, mail and handing over:

- **Work in the checkout,** on the branch the session gave you, whatever its name.
- **Push that branch after every commit:** `git push -u origin HEAD`. The repository is
  public, so the branch is too. Push nothing else, `master` and `bd dolt push` included,
  never force, and open no pull request.
- **Only read the beads.** A change you make to them never reaches the Mac. What you
  would have noted or filed goes in your final message.
- **Run `make test-database` before `go test`.** It installs PostGIS if the container
  lacks it, and starts the server the tests use. `make check` and `make mutate` do it for
  you.
- **Run the checks `CLAUDE.md` asks for.** Report one that fails because of the
  container. Don't work around it.
- **Your final message is the handover,** with what `docs/mail.md` asks of one. Before you
  send it, check that `git status -sb` shows nothing uncommitted and nothing ahead of
  the remote.
- **Copy it to the bead's mailbox,** `/mnt/project-files/air/mail/<bead>/`, as
  `<time>-implementer-handover.md`, with the logs of `make mutate` and any hand sweep in
  its `files/`.
- **Then stop pushing until the review arrives.** Answer it as When the Review Arrives
  says, with commits on the same branch.

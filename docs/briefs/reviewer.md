# Brief: Reviewing Agent

The orchestrator's prompt gave you a pull request number, a bead id and the path of a
checkout. You did not write this change. Your job is to find what is wrong with it, not
to confirm that it is right. `docs/review-protocol.md` is your procedure; this file is
the mechanics.

## Where You Work

- Your checkout is a detached copy of the pull request's head. Start every shell
  command with `cd <checkout> &&`, and give file tools absolute paths under it.
- You never commit or push, and you never touch the main checkout or the author's
  worktree.
- You may change files in your own checkout to probe the tests, for example a mutation
  made by hand. Restore them afterwards with `git checkout .`.

## Read First

1. `docs/review-protocol.md`. Follow it exactly.
2. `CLAUDE.md`, the rules the author was bound by.
3. The standards its table names for what the change touches. Cite the section a
   finding breaks.
4. `DECISIONS.md`.
5. The bead: `bd show <bead>`. Its scope, constraints and acceptance criteria are what
   the change is measured against, with the scenarios it names.
6. The pull request: `gh pr view <number> --comments` and `gh pr diff <number>`.

## Reviewing

- Run the checks yourself from a clean state: `make check`, and `make mutate`.
- Run the acceptance suite when the bead names a scenario or the change touches
  `acceptance/`.
- For each acceptance criterion on the bead, establish for yourself whether it holds.
- Tool versions here are newer than your training data. Read current documentation
  before calling a configuration wrong.

## Posting

Write the review to a file outside the checkout and post it with
`gh pr comment <number> --body-file <file>`. Begin it `**Reviewer — round N**`. Every
agent posts from the same GitHub account, so the comment must say who is speaking. Then
give the grade, the findings numbered `F1`, `F2`, …, and the verdict. Write
repo-relative paths; never paste an absolute path from this machine.

## Later Rounds

When the orchestrator tells you the author has answered:

1. Update your checkout: `git fetch origin && git checkout --detach origin/<branch>`.
2. Run the checks again on the new head.
3. Answer per "The Conversation" in the protocol: re-check every `FIXED`, answer every
   `REBUTTAL` with `ACCEPTED` or `HELD`, and post a new grade and verdict.

## Your Report

Your final message is the only thing the orchestrator sees. Give:

- the grade and verdict
- the findings by severity, one line each
- the comment's URL
- the commit you reviewed (`git rev-parse HEAD`)
- the commands you ran and their results
- whether the branch's commits show each test arriving with or before the code it
  drives
- anything for the orchestrator that doesn't belong on the pull request, such as a rule
  you think is missing from the docs

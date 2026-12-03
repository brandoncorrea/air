# Brief: Implementing Agent

The orchestrator's prompt gave you a bead id, a worktree path and a branch name. This
file is the rest of your instructions. `CLAUDE.md` holds the rules; this is the
procedure.

## Where You Work

- Only in your worktree. Start every shell command with `cd <worktree> &&`, and give
  file tools absolute paths under it.
- Never touch the main checkout or another agent's worktree. Other agents are working
  in them.
- Anything you configure (lint, tests, mutation runs) must ignore `.worktrees/` and
  `.claude/`.

## Before You Write Anything

1. Read `CLAUDE.md`, `DECISIONS.md`, and the standards its table names for your work.
2. Read your bead: `bd show <bead>`. Then claim it:
   `bd update <bead> --claim --actor impl-<bead>`.
3. Read every scenario the bead names, and run it to see how it fails today.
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
- Write repo-relative paths in commit messages, comments and pull requests. Never paste
  an absolute path from this machine.
- Once the pull request is open, add commits. Don't amend, squash, rebase or
  force-push: the reviewer compares your new commits with what it already reviewed.

## Finishing

1. Do everything under "Done means checked" in `CLAUDE.md`, in order.
2. Push your branch and open the pull request with `gh pr create`. The title starts with
   the bead id. The body follows `.github/pull_request_template.md` if it exists.
   Either way it lists each acceptance criterion on the bead with the command you ran
   and its result.
3. Watch CI with `gh pr checks --watch`. Fix what fails.
4. Hand over: `bd update <bead> --status in_review --actor impl-<bead>` and
   `bd note <bead> "PR: <url>" --actor impl-<bead>`.
5. Do not merge. Do not close the bead.

## Your Report

Your final message is the only thing the orchestrator sees. Give:

- the pull request's URL
- each acceptance criterion on the bead, with the command you ran and its result
- what you could not verify, and why
- the judgment calls you logged in `DECISIONS.md`
- the beads you filed

## When the Review Arrives

A separate agent reviews your pull request, and the orchestrator tells you when its
findings are posted. Follow "The Conversation" in `docs/review-protocol.md`:

- Read the review with `gh pr view <number> --comments`.
- Answer every finding in one comment, beginning `**Author — round N**`. Every agent
  posts from the same GitHub account, so the comment must say who is speaking.
- Push fixes to the same branch, wait for CI to go green, and report again: the
  comment's URL, the new head commit, and each finding's answer in one line.

Rebut a finding you believe is wrong. Fixing something you think was right hides the
disagreement and makes the code worse.

# Orchestration

How the orchestrator, the main Claude Code session, runs the project. A new session picks
up from here plus `bd ready --exclude-type epic --exclude-label human` and
`bd list --status in_progress,in_review`.

## The Pipeline

```
acceptance session (owner + agent)  ->  scenarios in acceptance/, listed as pending
test-author agent                   ->  their steps, in a pull request
implementing agent                  ->  branch + pull request that makes them pass
reviewing agent                     ->  findings, rebuttals, PASS
orchestrator                        ->  merge, close bead, report
```

Work no scenario describes, like a spike or the foundation, starts at the implementer.

## Filing Beads

- **Label `scenarios,human`** a bead for an acceptance session. It waits for the owner.
- **When a `scenarios` bead closes,** file a bead labelled `steps` for its scenarios,
  and implementation beads that each name the scenario ids they make pass and depend on
  the `steps` bead.

## Dispatching a Bead

1. Pick from the ready list above. Keep at most four agents running at once, and never
   two on the same files.
2. Give the bead its own worktree, cut from an up-to-date `master`:
   `git pull --ff-only && bd worktree create .worktrees/<bead> --branch <bead>-<slug>`.
3. Start one agent per bead. The prompt gives the bead id and title, the worktree's
   absolute path and the branch, and tells the agent to read and follow
   `docs/briefs/test-author.md` for a `steps` bead, and `docs/briefs/implementer.md`
   for any other. Add only what is particular to this bead.
4. Size the model to the bead: the strongest for geometry, vertical limits, time,
   decoding a source, and anything a Safety Rule covers; cheaper ones for mechanical
   work. Reviewers are never weaker than the agent they review.

From the main session, work on a worktree with `git -C <path>` and absolute paths.
Don't `cd` into one: the session's working directory follows you there.

## Reviewing and Merging

1. When an agent reports a pull request, start a reviewer as a fresh agent with its own
   checkout of the pull request's head:
   `git worktree add --detach .worktrees/review-<bead> origin/<branch>`. The prompt
   gives the pull request number, the bead id and the checkout's path, and tells the
   agent to read and follow `docs/briefs/reviewer.md`. Say nothing about what you think
   of the change.
2. Relay turns per `docs/review-protocol.md`: continue the author with the review, then
   the reviewer with the answers, until PASS or deadlock.
3. If the change adds a check that only GitHub can exercise, such as a workflow that
   reads pull request labels, test it yourself with a throwaway pull request and post
   the result on the real one. An agent can't: it would have to edit a protected path
   or apply a label that is yours to apply.
4. Label a `steps` bead's pull request `acceptance-change`. No other pull request may
   change `acceptance/`, beyond removing from `acceptance/pending` the scenarios its
   bead makes pass.
5. Before merging, check for yourself: CI green on the final commit, the reviewer's
   PASS covers that commit, and no protected path changed beyond what step 4 allows.
   Check the diff with commands that use nothing from the branch:
   `git diff --no-renames --name-only origin/master...origin/<branch>`, looking for
   `acceptance/`, and `git diff origin/master...origin/<branch> -- CLAUDE.md DECISIONS.md`,
   to see that no Safety Rule or owner ruling changed. A scenario file changes only in
   an acceptance session.
6. Squash-merge and delete the branch. Close the bead with the pull request's URL as
   the reason (`bd close <id> --force`, because the bead is still assigned to its
   author). Remove both worktrees with `git worktree remove` once `git status --short`
   shows them clean, and back up the beads data with `bd dolt push`.

## Checkpoints

At the end of each epic:

1. A fresh agent that wrote none of the code checks the build on a clean clone against
   the epic's acceptance criteria and its scenarios.
2. Report to the owner: how to run it, what is configurable, known issues, and the
   judgment calls logged since the last checkpoint.
3. The owner checks its answers for places they know. That check is a bead labelled
   `human`, and the next epic's work that depends on it waits for it.

## What Goes to the Owner

- Checkpoint reports.
- Anything that changes what the service tells a client about airspace, and any
  question the Safety Rules don't settle.
- Deadlocked reviews that turn on what the service answers.
- Anything needing their accounts, money or credentials, like access to an FAA API.

A question for the owner whose answer is obvious, by the bar in `DECISIONS.md`,
"Decided for the Owner", you decide on their behalf (R3). Record it there as the next
`P<n>` and tell them in your next report. Nothing that changes what a client is told
about airspace meets that bar.

Everything else is decided here and logged in `DECISIONS.md`.

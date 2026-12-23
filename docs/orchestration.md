# Orchestration

How the orchestrator, the mayor, runs the project. The mayor is a background Claude
session named `air-mayor`, and every agent it starts is a background session of its
own, so agents outlive the mayor that started them. A new mayor takes the role on with
`/mayor` (`.claude/skills/mayor/SKILL.md`), which starts from here.

## The Pipeline

```
acceptance session (owner + agent)  ->  scenarios in acceptance/, listed as pending
test-author agent                   ->  their steps: local branch + handover
implementing agent                  ->  local branch + handover that makes them pass
reviewing agent                     ->  findings, rebuttals, PASS
merging agent                       ->  checks on master + branch, push master, close bead
mayor                               ->  report
```

Only work that changes nothing a client is told or a person sees starts at the
implementer: a spike, a refactor, docs, tooling or a dependency. A feature's UI also needs
a design the owner approves (Design Bake-offs, below). Branches stay on this machine, a
cloud session's apart (Cloud Sessions, below), and the agents on a bead talk through its
mailbox (`DECISIONS.md`, R4; `docs/mail.md`). Agents check their own work here, and the
merging agent checks each candidate before it lands (J5).

## Acceptance Tests First

No code is written toward an answer, or toward what the UI shows, before its scenarios are
approved, stepped and failing (R34). Domain and loading code counts.

- **Make each implementation bead depend on the `steps` bead** of every area it serves
  first, so `bd ready` never offers it early. One you find ready without its scenarios
  isn't ready: add the dependency.
- **The harness and the scenarios come first.** Until each area has its scenarios, dispatch
  the harness, `steps` beads and what they depend on, bug fixes, and work that needs none.
- **A bug fix starts with a scenario too,** when the bug changes what a client is told or a
  person sees.
- **A session waits for the owner.** Put the areas waiting for one at the top of every
  report.

## Filing Beads

- **Label `scenarios,human`** a bead for an acceptance session, one per area the
  service answers about. It waits for the owner. File its `steps` bead with it, or as
  soon as you see one filed without: the `steps` bead depends on it, on the acceptance
  harness and on the API contract, and each implementation bead that will make one of
  its scenarios pass depends on the `steps` bead.
- **When a `scenarios` bead closes,** note the approved ids on its `steps` bead, and on
  each implementation bead the ids it makes pass. File an implementation bead for any
  scenario none covers.
- **For each area's UI,** file a `design` bead, an approval bead labelled
  `design,human` that depends on it, a `steps` bead for the UI's scenarios, which the
  area's acceptance session settles with the rest, and a `ui` bead that depends on the
  approval, on those steps and on the API beads whose answers it shows (R12, R34).
- **Write each bead for a first-time pass.** For anything that checks, guards or
  refuses, list in its acceptance criteria the inputs it must handle. For anything that
  can grow, give the limits.

## Dispatching a Bead

1. Pick from `bd ready --exclude-type epic --exclude-label human`, within what the
   owner's rulings allow (R34 puts scenarios before code). Keep at most four agents
   working at once, and never two on the same files. The owner's other projects run
   agents on this Mac too: check `sysctl -n vm.loadavg` before adding one, and hold
   back when it is high.
2. Give the bead its own worktree, cut from an up-to-date `master`:
   `git pull --ff-only && bd worktree create ../air.worktrees/<bead> --branch <bead>-<slug>`.
   Keep every worktree there, beside the checkout and never in it: a session started in
   the main checkout, like yours and the merge queue's, loads the `CLAUDE.md` and
   `.claude/rules/` of any folder below it once it reads a file there (R21, air-tq7.33).
   Make its mailbox (`docs/mail.md`) and a scratch directory outside the repository
   (`mktemp -d -t impl-<bead>`). Claim the bead for its agent, so no later pick takes
   it again: `bd update <bead> --claim --actor impl-<bead>`. A shelved bead stays
   claimed. Label a `steps` bead `acceptance-change` now
   (`bd label add <bead> acceptance-change`): its agent runs the protected-paths check
   before it hands over. No other bead may change `acceptance/`, beyond removing from
   `acceptance/pending` the scenarios it makes pass. Label a bead `settings-change`
   only once the owner has approved its change to `.claude/settings.json`, the root's
   `.mcp.json`, `.claude/agents/`, or a skill's or command's file that has or gains
   hooks, quoting the approval on the bead (R14, R20).
3. Start the agent as a background session, from a subshell so your own directory
   doesn't move:

   ```sh
   (cd ../air.worktrees/<bead> && claude --bg -n impl-<bead> \
     --permission-mode bypassPermissions --model opus --effort <effort> "<prompt>")
   ```

   `.claude/settings.json` gives every session in the checkout and its worktrees
   `CLAUDE_CODE_RETRY_WATCHDOG=1`, so it waits out a usage limit instead of failing its
   turn. Don't pass it in the environment: a background session doesn't take its
   starter's.

   The prompt gives the bead id and title, the worktree's absolute path, the branch,
   the mailbox and the scratch directory, and tells the agent to read and follow
   `docs/briefs/test-author.md` for a `steps` bead (named `steps-<bead>`), and
   `docs/briefs/implementer.md` for any other. Add only what is particular to this bead.
4. Give every session its model and effort, both, every time (Model and Effort, below).
5. Set its phase, with both ids `claude agents --json` gives: `--resume` takes the
   `sessionId`; `claude stop` and `claude rm` take the `id`.
   `bd set-state <bead> phase=implementing --reason "impl-<bead>, session <sessionId>,
   id <id>, <branch>"`.

Work on a worktree with `git -C <path>` and absolute paths. Never `cd` into one: the
Bash tool keeps a `cd` that succeeds, and your session moves there.

### Model and Effort

Everything runs on Opus, and the work sets the effort (R26).

| Bead | Implementer | Reviewer |
|---|---|---|
| Hard: geometry, vertical limits, time, decoding a source, anything a Safety Rule covers | high | high |
| Tricky or vague: a bug whose cause isn't known, a design still open, a bead that is mostly writing tests | high | high |
| A clear plan, the default: an endpoint with its scenarios named, a known fix, a refactor, docs, mechanical edits | low | high |
| High has already fallen short on it | xhigh | high |

- **The mayor** plans and orchestrates at high.
- **Test-author agents** run at high.
- **Merging agents** run at low, and **investigators** at high. The ruling names
  neither: this is the orchestrator's reading of it.
- **Not for coding agents:** Sonnet, Haiku, and medium effort. Max isn't for coding
  either, only for the hardest other problems when a long wait is fine.
- **Name the model by its alias,** `opus`, never by a version, so that it is always the
  newest. From Claude Code 2.1.354 the alias gives Opus 5.6; an older Claude Code gives
  5.5 and says nothing.

What the picks rest on. The minutes only compare one setting with another: they don't
say how long a bead takes. The two kinds don't compare with each other either, since the
coding ones are measured and the general ones are estimates.

| Opus 5.6 | Coding score | Coding minutes, measured | General score | General minutes, estimated |
|---|---|---|---|---|
| low | 57 | 13.4 | 59 | 4.2 |
| high | 59 | 18.2 | 61 | 5.7 |
| xhigh | 60 | 24.3 | 62 | 8.8 |
| max | not for coding | not for coding | 65 | 26.1 |

Source: "Claude model and effort picks by value", 2026-12-22, from Artificial Analysis's
Coding Agent Index v2.1 (coding) and Intelligence Index v5.1 (general).

## Cloud Sessions

Air's Claude Project runs the whole pipeline in the cloud (R29). One of its threads is the
orchestrator, and every other agent is a thread of its own, started by the project's
coordinator at the orchestrator's request. The briefs hold, with these differences:

- **The mailbox** is `/mnt/project-files/air/mail/<bead>/`, which every thread sees. An
  agent tells another by messaging its thread, and the orchestrator in place of
  `air-mayor`.
- **The implementer** follows its brief's section In a Cloud Session, and answers the
  review on the branch it pushed.
- **The reviewer** is a fresh thread that wrote none of the change. It fetches the branch
  from GitHub, reviews `origin/<branch>`, and reruns `make mutate` when the implementer's
  log isn't in the mailbox.
- **The merging agent** is another thread, one at a time. It fetches the branch from GitHub
  and follows `docs/briefs/merger.md` from there. It works in the container's own checkout,
  so it has no worktrees or scratch directories to remove. GitHub refuses to delete a
  branch from there, so the Mac deletes the `queue/<bead>` and cloud branches. Only
  `gh api` works there, so it starts the check with
  `gh api -X POST repos/{owner}/{repo}/actions/workflows/check.yml/dispatches`.
- **The beads are read-only in the cloud,** since GitHub refuses `bd dolt push` from there.
  Instead of checking a bead's status, claiming, noting or closing it, an agent gives the
  orchestrator the `bd` commands, and the owner has the Mac run them.
- **At most four agents** work at once, reviewers and the merging agent included.

## Waking an Agent

- **Wake an agent only when it must act now:** a round, a ruling, a result it waits
  for. A rule change, a brief change or "`master` moved" rides with its next message.
- **If `claude agents --json` lists it,** `SendMessage` it by name. If not, it stopped:
  idle sessions stop after about an hour. Resume it from a subshell in its own
  directory, as you started it:
  `(cd <its worktree> && claude --resume <sessionId> --bg "<message>")`, with no other
  flag. Any other flag starts a copy under a new id instead.
- **Past about 250k tokens, start a fresh agent instead.** Check before waking it:
  `sh .claude/skills/mayor/context-size.sh <sessionId>`. Stop the old session
  (`claude stop <id>`), start a fresh one under the same name, tell it in its prompt
  that it is resuming, and note the new session's ids in the bead's phase.

## Reviewing and Merging

1. **When a handover arrives, start a reviewer at once,** from its own detached
   checkout of the branch's head:
   `git worktree add --detach ../air.worktrees/review-<bead> <branch>`. Start it as the
   background session `review-<bead>`, as in Dispatching. The prompt gives the bead
   id, the branch, the mailbox, the implementer's name, the checkout's path and a
   scratch directory (`mktemp -d -t review-<bead>`), and tells it to read and follow
   `docs/briefs/reviewer.md`. Say nothing about what you think of the change. Set the
   phase to `review`.
2. **The two agents talk directly** (`docs/review-protocol.md`, `docs/mail.md`). Read
   every file you are copied on. Settle a question that is yours in
   `<time>-orchestrator-O<n>.md`, numbered per bead, and tell both agents. Say in it
   that it is the orchestrator's ruling: to an agent, your words read as the owner's
   unless you say otherwise. Note each round's grade and verdict on the bead with its
   file's name, and keep the phase at `review` or `answering`.
3. **When the newest reviewer file gives PASS on the branch's head,** set the phase to
   `ready`, and start a merging agent as the background session `air-merge-queue`,
   from the main checkout. The prompt gives a scratch directory and the beads to take,
   each with its branch, its mailbox and its implementer's name, and tells it to read
   and follow `docs/briefs/merger.md`. Take several beads in one run where you can. If
   `air-merge-queue` is already live, send it the bead instead: two sessions with one
   name can't be messaged. Set each bead's phase to `merging`.
4. **When it reports,** read its file in each bead's mailbox.
   - Landed: stop and remove the bead's sessions (`claude stop <id>`,
     `claude rm <id>`), by the ids `claude agents --json` shows.
   - Not landed: set the phase to `answering`. The implementer has the failure file
     and answers it as a finding, and the reviewer looks again. A failure the change
     cannot have caused is yours to rerun once; say why on the bead.
5. **A check that only GitHub can run,** like the merge candidate's workflow, can't run
   before it is on `master`. Watch its first runs after the merge yourself, and file a
   bead for what fails.

## Design Bake-offs

A feature's UI is built to a design the owner approved (R12), and to scenarios that have
failed (R34).

1. A `design` bead's agent builds its variants as a preview page of files, with
   `index.html` as the entry, to the rules in `docs/standards/ui.md`. It gives the
   build's command in the handover. The bead is reviewed and merged like any other.
2. Once it lands, build the page from `master` in a detached checkout in
   `../air.worktrees/`. Send the owner's interactive session the directory's absolute
   path, the bead and a title. That session reads every file and publishes the page as
   a private claude.ai page (R19).
   Note the link it sends back on the approval bead, and tell the owner in your next
   report that it waits for them.
3. The owner answers in the page's comments. Their session sends you the comments, or
   you ask it for them. Copy them into the approval bead's mailbox as
   `<time>-orchestrator-owner.md`, the owner's words unchanged, and note the file's
   name on the bead.
4. Approved: close the approval bead, naming the variant and the file. Another round
   asked for: file the next round's `design` bead with that file in its mailbox, and
   make the approval bead depend on it.
5. The `ui` bead builds the approved variant against air's API and removes the others
   from the preview page.

Never share a design page or change who can see it: it is the owner's.

## When an Agent Goes Quiet

- **Notice it.** `claude agents --json` shows each agent busy or idle, and an idle
  notice (`SendMessage` with `notify_when_idle`) reaches you between your turns. An
  agent that should be working and whose transcript hasn't been written for two hours
  has stopped, whatever it shows. So has one whose last record is a tool call with no
  result for fifteen minutes: a foreground call can't run past ten.
  `.claude/skills/mayor/watch-stalls.sh` checks both.
- **Unless it is waiting out a usage limit.** A session waits for the reset, writing
  nothing, so a quiet one may only be waiting: `claude logs <name>` shows it. Leave it.
- **Restart it.** Stop the session, then resume it with a message that names the
  command that stalled and what to do instead.

## Checkpoints

At the end of each epic:

1. A fresh agent that wrote none of the code checks the build on a clean clone against
   the epic's acceptance criteria and its scenarios. It has GitHub Actions run the full
   mutation run on `master`'s head, once:
   `gh workflow run check.yml --ref master -f commit=<sha> -f mutate-all=true`.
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

Everything else is decided here, and logged in the bead's `decisions/<bead>.md`, as an
orchestrator's ruling in its mailbox, or, if it belongs to no bead, in `DECISIONS.md`.

## Phases and Resuming

Agents outlive the mayor, but not a shutdown, and an idle one stops after about an hour.
The record says where each bead is, so any mayor can pick it up.

- **Phase.** Keep each bead's phase current as you dispatch, read each round and send
  beads to merge: `bd set-state <bead> phase=<value> --reason "<what, which commit,
  which session>"`. `bd show <bead>` keeps the history; `bd state <bead> phase` gives
  the present.

  | Phase | Means | A new mayor |
  |---|---|---|
  | `implementing` | An implementer is building it | Lets it work if listed; else resumes it |
  | `review` | The handover is written and a reviewer is on a round | The same, for the reviewer |
  | `answering` | The implementer is answering a round | The same, for the implementer |
  | `ready` | The reviewer's PASS covers the branch's head | Starts a merging agent |
  | `merging` | A merging agent has it | Checks `master` and the mailbox; starts one if it hasn't landed |
  | `shelved` | Stopped on purpose, branch kept | Leaves it, unless its blocker has closed |

- **Notes.** Agents note the milestones a resumer needs, each with its file's name. You
  note each round's grade and verdict.
- **Resuming.** A session that can't be resumed, or is past about 250k tokens, is
  replaced by a fresh one told it is resuming; the briefs say what that means.
- **A fresh mayor about once a day.** The supervisor replaces a mayor that has run
  about a day, between its turns (air-tq7.11). The fresh one reads the record better
  than the old one remembers it, so the record must be current at every turn's end.
- **Before ending a session** with agents still working, set each bead's phase and a
  note on what its agent was doing.

## Process Docs

Edit the process docs `docs/review-protocol.md` lists on `master` yourself. Pull first,
then commit and push at once, so the merging agent's `master` stays a fast-forward.
Every agent on a bead in flight must hear of the change, with its commit, in its next
message: an agent reads its brief once, when it starts. Code, tests and configuration
always go through the pipeline.

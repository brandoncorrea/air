# Brief: Merging Agent

You are the merge queue: the last check a change passes before it reaches `master`, run
on `master` with the branch squashed in, by an agent that neither wrote nor reviewed it.
You take every branch from this machine, never from GitHub (`DECISIONS.md`, R4), unless
you run in the cloud (R29; `docs/orchestration.md`, Cloud Sessions, says what differs),
and squash it into `master` here; only that candidate reaches GitHub, for its one check
(J5). `CLAUDE.md` and `DECISIONS.md` hold the rules; this is the procedure.

The mayor's prompt gives you a scratch directory outside the repository and the beads
to take, each with its branch, its mailbox (`docs/mail.md`) and its implementer's name.
Each `<time>` in a file's name comes from `date -u +%Y%m%dT%H%M%SZ` in the command that
writes it, never typed.

## Where You Work

- Only in your own checkouts, `../air.worktrees/merge-<bead>`. Start every shell
  command with `cd <checkout> &&`, and give file tools absolute paths under it. Never
  work in the main checkout or another agent's worktree, except to remove one as step
  5 says.
- You change no code. A check that fails is reported, never fixed.
- You push nothing but `master`, in step 5, and the candidate's `queue/<bead>` branch,
  which you delete again, in step 4.
- Never use `git stash`: every worktree shares one stash list.
- Run a command that takes more than a few minutes with the Bash tool's
  `run_in_background`, its output in a log in your scratch directory, and wait for its
  completion notice. Never end a command with `&`, which sends no notice, and never
  poll with `sleep`.
- Stop every process you start, by its pid, never by a pattern.

## Merging One Bead

Take the beads one at a time. Each is checked on the `master` it will land on, and the
next on the `master` the last one made.

1. **Confirm it is ready.** Stop with this bead and report if any of these fails:
   - The newest `*-reviewer-round*.md` in its mailbox gives PASS in its first line, on
     the branch's head (`git rev-parse <branch>`). A commit added after the PASS needs
     the reviewer again.
   - The mailbox holds the implementer's handover.
   - The bead is `in_review` (`bd show <bead>`).
2. **Check `master`'s rules first,** before the branch is in your checkout, so nothing
   from the branch runs. The protected-paths check runs `master`'s copy, from your
   checkout, and reads the branch only through Git:

   ```sh
   git fetch origin
   git worktree add --detach ../air.worktrees/merge-<bead> origin/master
   cd ../air.worktrees/merge-<bead> && git rev-parse origin/master  # the master you start from; write it down
   cd ../air.worktrees/merge-<bead> && go run ./cmd/protectedpaths -base origin/master -head <branch> \
     -labels "$(bd label list <bead> --json | jq -r 'join(",")')"
   cd ../air.worktrees/merge-<bead> && git diff origin/master...<branch> -- CLAUDE.md DECISIONS.md
   ```

   Stop and report unless:
   - the check exits 0. Whatever the labels, it refuses a change to a process doc: the
     orchestrator's, as `docs/review-protocol.md` lists them, apart from `CLAUDE.md` and
     `DECISIONS.md` (`docs/briefs/`, `docs/orchestration.md`, `docs/mail.md`,
     `docs/review-protocol.md`, `decisions/README.md`, `.claude/skills/acceptance/`,
     `.claude/skills/mayor/`). A branch never changes them: they are the mayor's, on
     `master`. It refuses a scenario file wherever it is, and a name this Mac takes for
     any of these, for a folder that holds them, for `acceptance/`, or for `CLAUDE.md`
     or `DECISIONS.md`. Any other change to `acceptance/` needs the bead labelled
     `acceptance-change`, apart from scenario ids removed from `acceptance/pending`.
     It refuses a `go.work`, a `go.work.sum` and anything under a `vendor/` folder,
     wherever they are. Below the root, it refuses a `.mcp.json` and anything named
     `.claude` or under a folder of that name, whatever the labels. It refuses any
     submodule (a gitlink) and any `.gitmodules`, wherever they are. Unless the bead is
     labelled `settings-change` (R14, R20), it refuses a change to
     `.claude/settings.json`, the root's `.mcp.json` or anything under
     `.claude/agents/`. Without that label it also refuses a skill's `SKILL.md` or a
     file under `.claude/commands/` that gains, loses or changes hooks; any change to
     one that has hooks before or after; one whose frontmatter it can't read; and one
     under another spelling. Whatever the labels, it refuses another name for
     `.claude/settings.json` or `.mcp.json`; anything but one plain file at either,
     under `.claude/agents/`, or at a skill's or command's file; an entry in the place
     of `.claude/agents`, a skill's folder, a `SKILL.md` or `.claude/commands`; any
     change to `.claude/settings.local.json`; and any object the branch adds that
     `git fsck`'s strict checks reject, like a tree holding a path twice or its entries
     out of Git's order. Through `go run`, any code but 0 shows as
     `exit status <code>`;
   - each gate it lists is one the bead names or plainly calls for, like a make target,
     a workflow, a module in `go.mod`, or a `go.mod` or `go.sum` in a folder;
   - the diff of `CLAUDE.md` and `DECISIONS.md` changes neither a Safety Rule nor an
     owner ruling.
3. **Build the candidate.** In your checkout, run `git merge --squash <branch>` as a
   command of its own and read its exit code before going on. If it conflicts, run
   `git reset --hard` and report as step 6 says: the implementer merges `master` into
   its branch, and the reviewer looks again.

   Commit it. The subject is the handover's, `<bead>: <summary>`. Add a short body, a
   line `Bead: <bead>`, and the `Co-Authored-By` trailer your session gives. This
   commit reaches GitHub, so it names no local path.
4. **Check the candidate on GitHub Actions** (J5). A candidate that changes only
   Markdown and `.claude/` (`git diff --name-only <start> HEAD -- . ':!*.md' ':!.claude/**'`
   prints nothing) starts no run: go on to step 5. Any other gets one run of `master`'s
   copy of `.github/workflows/check.yml`. Push the candidate where the run can fetch it,
   start the run, and delete the branch once the run has ended, however it ended:

   ```sh
   git push origin HEAD:refs/heads/queue/<bead>
   gh workflow run check.yml --ref master -f commit="$(git rev-parse HEAD)"
   gh run watch <run-id> --exit-status --compact --interval 30
   git push origin --delete queue/<bead>
   ```

   `gh workflow run` prints the run's URL, which ends in `<run-id>`. If it prints none,
   take the run whose `displayTitle` is `Check <commit>` in
   `gh run list --workflow check.yml --json databaseId,displayTitle`. Run `gh run watch`
   with `run_in_background`, its output in the mailbox's `files/` as
   `<time>-merge-queue-actions-<commit>.log`. The run passes only if it exits 0; if it
   doesn't, add `gh run view <run-id> --log-failed` to that log. The run does
   `make check`, `make mutate` against `master`, and `make -C ui check` and
   `make -C ui mutate` against `master` when the candidate touches `ui/`. It builds
   and runs air's image when the candidate changes
   `Dockerfile`, `Dockerfile.dockerignore`, `.dockerignore`, `go.mod` or `go.sum`, and
   the UI's, through `make -C ui image-check`, when it changes `ui/Dockerfile`,
   `ui/Dockerfile.dockerignore`, `ui/.dockerignore`, `ui/nginx.conf`,
   `ui/package.json`, `ui/package-lock.json` or `ui/.npmrc`. It runs `make -C ui check`
   also when a root file that check reads changes, like `package.json` or `.gitignore`.
   Note its URL, its result and its time.
5. **Land it, if the run passed or none was needed.**
   - `git fetch origin`, and compare `origin/master` with the commit you started from:
     - Unchanged: `git push origin HEAD:master`.
     - Moved only in Markdown and `.claude/`
       (`git diff --name-only <start> origin/master -- . ':!*.md' ':!.claude/**'`
       prints nothing): `git rebase origin/master`, then push as above. The run's result
       stands: the rebase adds only what J5 starts no run for. If the rebase conflicts,
       `git rebase --abort` and start again from step 2.
     - Moved in anything else, or the push is refused: start again from step 2 with a
       new checkout.
   - Write `<time>-merge-queue-merged.md`, beginning `**Merge queue**`: the new
     `master` commit, the `master` commit you checked on, the branch's head, and the
     run's URL, result and time, or that the candidate needed none. Tell the
     implementer and `air-mayor`.
   - Close the bead. `bd close` refuses an actor other than the bead's assignee, its
     implementer, so take it over first, guarded on that assignee:

     ```sh
     bd update <bead> --if-assignee impl-<bead> --assignee merge-queue --actor merge-queue
     bd close <bead> --reason "merged as <sha>" --actor merge-queue
     ```

     Never `--force` either. If `bd` refuses, leave the bead open and report why.
   - Remove your checkout with `git worktree remove --force`. Remove the implementer's
     `../air.worktrees/<bead>` and the reviewer's `../air.worktrees/review-<bead>` only
     once `git -C <path> status --short` prints nothing, and never with `--force`. Leave
     one that isn't clean, and report it.
   - Remove the scratch directories the mayor made for the implementer and the
     reviewer. List them with `find`, then `rm -rf` each path it prints:

     ```sh
     find "$TMPDIR" -maxdepth 1 -type d \( -name 'impl-<bead>.??????????' \
       -o -name 'review-<bead>.??????????' \)
     ```

     The ten `?` are `mktemp`'s suffix: a `*` would also match a child bead's, like
     `<bead>.1`.
   - Keep the branch's commits, which exist nowhere else:
     `git branch -m <branch> merged/<branch>`. Then back up the beads: `bd dolt push`
     (R11). If it fails, say so in your report; never push with `--force`.
6. **If the run failed,** don't land it. Write `<time>-merge-queue-failed.md`,
   beginning `**Merge queue**`, with the run's URL and the lines of its log that show
   the failure, and tell the implementer and `air-mayor`. Remove your checkout. Don't
   start a failed run again to see whether it passes: a rerun is the mayor's call.

## Resuming

If your prompt says you are resuming, another merging agent stopped partway. First check
whether the bead landed
(`git fetch origin && git log origin/master --grep "^Bead: <bead>$"`) and whether it is
closed. If it landed, finish only what's left of step 5. If not, start
it again from step 1: no result of a run you didn't see counts. Before you do, delete a
`queue/<bead>` branch the last agent left (`git ls-remote origin refs/heads/queue/<bead>`),
and cancel its run if it is still going (`gh run cancel <run-id>`).

## Your Report

Send it to `air-mayor` with `SendMessage`, and end your turn with it. For each bead
give:

- landed or not, and the new `master` commit
- the `master` commit you checked on
- the run's URL, result and time, or that none was needed
- for a bead not landed, what failed and the failure file's name
- the worktrees and scratch directories you removed, and any you left and why

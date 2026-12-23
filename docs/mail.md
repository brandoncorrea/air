# Mail

Agents talk through a mailbox per bead, never on GitHub (`DECISIONS.md`, R4). GitHub
sees only `master`, the merge candidates the merging agent checks there, the beads (R11)
and cloud sessions' branches (R25).

## The Mailbox

- **Where:** one folder per bead in the repository's shared git directory, the same
  from every worktree. Nothing commits or pushes it.

  ```sh
  MAIL="$(git rev-parse --path-format=absolute --git-common-dir)/mail/<bead>"
  mkdir -p "$MAIL"
  ```

  In the cloud it is `/mnt/project-files/air/mail/<bead>/` (R29).

- **One file per message,** named `<time>-<role>-<kind>.md`:
  - `<time>` comes from `date -u +%Y%m%dT%H%M%SZ`, run in the command that writes the
    file (`T=$(date -u +%Y%m%dT%H%M%SZ)`). Never type a time: one typed by hand sorts
    out of order.
  - `<role>` is `implementer`, `reviewer`, `orchestrator` or `merge-queue`. A
    test-author writes as `implementer`.
  - `<kind>` says what it is: `handover`, `round1`, `O1`, `merged`, `failed`,
    `progress`.
- **The first line** names the speaker and the commit:
  `**Reviewer — round 2** on <commit>: PASS`, `**Implementer — round 1** on <commit>`,
  `**Orchestrator — O1**`, `**Merge queue**`.
- **Never edit or delete** a file once written, yours or anyone's. Correct it with a new
  one.
- **Files another agent must read,** such as check logs and reproductions, go in the
  bead's `files/` folder, not only in your scratch directory. Name a check's log
  `<time>-<role>-<check>-<commit>.log`, with the short commit it ran on
  (`…-implementer-mutate-1a2b3c4.log`), so no run overwrites another.

## Telling the Other Agent

Every agent is a background Claude session with a name: `air-mayor`, `impl-<bead>`,
`steps-<bead>`, `review-<bead>`, `air-merge-queue`. The owner's other projects run
agents on this Mac, so a name says it is air's.

- **After writing a file,** send one line with `SendMessage` to the agent it's for, by
  name, giving the bead and the file's name. Send the same line to `air-mayor`, who
  reads every file.
- **If a send fails** ("No agent named … is reachable"), that session has stopped:
  idle sessions stop after about an hour. Send the line to `air-mayor` alone and say
  so; the mayor wakes it. The file is the message; the line only wakes its reader.
- **On receiving a line,** read the file and act on it at once. Don't wait for the
  mayor.
- **A finding that needs a ruling** contradicts a scenario or an owner ruling, is the
  owner's to answer, or lies outside the bead. Tell `air-mayor` which, and carry on with
  the rest. The mayor answers in `<time>-orchestrator-O<n>.md` and tells both agents.

## What Replaces the Pull Request

- **The handover.** When the implementer's checks pass, it writes
  `<time>-implementer-handover.md`:
  - the bead, the branch, its head commit, and the commit the checks ran on;
  - each acceptance criterion on the bead, with the command run and its result;
  - each `//nomutant` directive the change adds, with its reason, and the log of any
    hand sweep of a shell script;
  - what couldn't be verified, and why;
  - the squash commit's subject, `<bead>: <summary>`.
- **The branch stays on this machine,** unless a cloud session made it (R25). Never push
  it. The reviewer and the merging agent read it from the shared repository.
- **Labels go on the bead.** A `steps` bead carries `acceptance-change`, added by the
  orchestrator, so its branch may change `acceptance/`.
- **Bead notes hold state and a file's name, never findings or local paths.**
  `bd dolt push` publishes the beads, history included (R11). The findings live in the
  mailbox. A note says "round 2 C, see `<file name>`".

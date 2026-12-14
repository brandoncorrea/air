# air-tq7.11 — Keep the factory running while the Mac is plugged in and online

## O1. Tests touch only what they started (the orchestrator's ruling)

The orchestrator's ruling, not the owner's, copied from the mailbox
(`20261214T153746Z-orchestrator-O1.md`). This bead's tests start real sessions and a
real launchd agent on the Mac the factory runs on, beside the live mayor (`air-mayor`),
its agents and the owner's Remote Control. So:

1. **No test touches what it didn't start.** No test stops, replaces, resumes or
   messages `air-mayor` or any other session it didn't start. It stops only by the id
   it recorded when it started the session, never by name or pattern.
2. **The mayor's start command is a setting,** like its session name and the launchd
   label. A test starts its stand-in mayor on Haiku with a trivial prompt, never
   `/mayor`: a session told it is the mayor reads the skill and dispatches beads, and
   two mayors dispatch the same beads.
3. **The Remote Control command is a setting too.** A test stands it in with a
   harmless long-running command, and never starts or stops a real
   `claude remote-control`.
4. **Never install the supervisor under its real label or with the real mayor's
   name.** That would replace the live mayor. It is installed for real after it lands,
   when the owner says.
5. **A test cleans up after itself:** it unloads and removes the plist it installed in
   `~/Library/LaunchAgents`, and checks that nothing it started is still running.
6. **Tests that start sessions stay out of `make check`.** They spend tokens and need
   this Mac, and `make check` also runs on GitHub Actions (J5). Run them by hand and
   put their logs in the mailbox's `files/`.

## O2. A resumed mayor catches up only when it may have missed something (the orchestrator's ruling)

The orchestrator's ruling, not the owner's, copied from the mailbox
(`20261214T162243Z-orchestrator-O2.md`). It answers D2. Neither choice in D2 works
alone:

- **No prompt** misses work. While the mayor is stopped, an agent's line to it fails
  and its file waits in the mailbox; a mayor woken idle never reads it. The mayor's
  stall watcher also died with it, and nothing restarts it.
- **`/mayor`** reruns the whole take-over, every rule reread, once per idle hour,
  overnight included. The account shares its usage limits with the owner's other
  projects.

So the supervisor decides, at no token cost, whether there is anything to catch up on:

1. **Resume with a catch-up prompt** when a bead is in flight
   (`bd list --status in_progress,in_review` lists one) or a file under the mailboxes
   is newer than the mayor's transcript. The prompt is a setting, defaulting to:

   > The supervisor resumed you after you stopped while idle. Read what changed while
   > you were stopped: the beads in flight, each one's phase, and the mailbox files
   > newer than your last turn. Act on what is new, restart the stall watcher if agents
   > are working, then end your turn.

2. **Otherwise resume with no prompt.**
3. **A fresh mayor,** whether the first or the day-old one's replacement, still starts
   with `/mayor`.

When it can't tell (`bd` fails, or the transcript can't be found), it uses the
catch-up prompt: a turn wasted beats a handover missed.

## D1. Go tests drive the shell scripts against stand-in commands

The supervisor is shell and launchd, as the bead's design says, but `make check` runs
only Go's tests and the testing standard asks for testify. So the scripts' unit tests
are Go tests in `supervisor/`, which run each script with stand-ins for `claude`,
`curl` and the other commands it calls first on its `PATH` (`supervisor/testdata/bin`).
They start no session and need no Mac, so they run in `make check`, on GitHub Actions
too. Weighed: a shell test runner such as bats, a new tool and a `Makefile` change; and
tests run only by hand, which the standard forbids as a behavior's only cover.

## D2. A stopped mayor is told to catch up only when it may have missed something

O2 replaced this call's first answer, which resumed the mayor with `/mayor` every time.
The supervisor resumes the mayor it started with `AIR_MAYOR_CATCH_UP_PROMPT` when
`bd list --status in_progress,in_review --json`, run in the checkout, lists a bead, or a
file under the mailboxes was written after the mayor's transcript was; otherwise it
resumes it with no prompt, which costs nothing. It finds the transcript by its session
id under `~/.claude/projects`, rather than rebuild the folder name claude makes from the
checkout's path, and the mailboxes in the checkout's shared git directory, as
`docs/mail.md` does. When `bd` fails, or the transcript or the mailboxes can't be found,
it resumes it with the catch-up prompt.

## D3. The supervisor manages only the mayor it started

It records the session id of each mayor it starts, and resumes, replaces or stops only
that one. A live session under the mayor's name that it didn't start, like the
`air-mayor` running when it is first installed, is left alone; once that one stops,
the supervisor starts its own. O1 asks this of tests; the supervisor does the same, so
it never stops a session the owner or another mayor started.

## D4. A day-old mayor is replaced between its turns

The supervisor stops the mayor it started once that mayor has run a day and claude
lists it idle, then starts a fresh one. Stopping it at once could cut a turn off partway
through a bead update or a ruling. The mayor ends turns often, so the wait is short.

## D5. Online means api.anthropic.com answers

Before each mayor check, `curl` asks `https://api.anthropic.com` for anything within ten
seconds; any HTTP answer counts. Offline, the check does nothing and logs nothing.
Weighed: a default route, which says nothing about reaching Claude.

## D6. Uninstalling stops the mayor the supervisor started

The bead asks that uninstalling leave nothing running. `uninstall.sh` boots the agent
out, which stops caffeinate and Remote Control with it, waits for it to stop (D8), then
stops the mayor the supervisor recorded, by its id. Its conversation is kept, and the logs stay in
`~/Library/Logs/<label>/`.

## D7. The Remote Control setting is a command split into words

`AIR_REMOTE_CONTROL` is a command and its arguments, unquoted, run with `exec`, so the
pid the supervisor holds is Remote Control's own and stopping the supervisor stops it.
Through `sh -c`, a shell could sit between them and leave it running. It restarts two
minutes after it exits, so one that fails at once doesn't spin.

## D8. After bootout, the scripts wait up to 30 s for the agent to stop

`launchctl bootout` returns before the supervisor exits, and the supervisor finishes a
check in progress first, which may start and record a mayor. So `install.sh` waits before
it bootstraps the agent again, which fails until the old one has gone, and
`uninstall.sh` waits before it reads which mayor to stop. Each polls `launchctl print`
every two seconds. launchd kills a job 20 s after TERM by default, but a process stuck
in the kernel can outlive that, so after 30 s each script stops and says to run it
again. Weighed: waiting without a bound, which would hang on such a process.

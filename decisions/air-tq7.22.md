# air-tq7.22 — Keep supervisor tests from reaching the real air.supervisor label by default

## O1. The tests also refuse the real mayor's settings (the orchestrator's ruling)

The orchestrator's ruling, not the owner's, copied from the mailbox
(`20261214T220359Z-orchestrator-O1.md`). Whatever runs `install.sh` in a test refuses,
before anything runs:

- `AIR_MAYOR_NAME` empty or `air-mayor`;
- `AIR_MAYOR_PROMPT` empty or `/mayor`;
- `AIR_REMOTE_CONTROL` empty or the real `claude remote-control` command.

And it refuses any label that holds a "/". "The real command" is taken as any command
with a word that names `claude`, by a path too, and `/mayor` as any prompt whose first
word it is, since arguments run the skill too: the fail-safe readings.

## O2. The catch-up prompt is refused too (the orchestrator's ruling)

The orchestrator's ruling, not the owner's, copied from the mailbox
(`20261214T221155Z-orchestrator-O2.md`). The default catch-up prompt tells a session to
do the mayor's work, so a stand-in resumed with it would act as a second mayor. The tests
also refuse:

- `AIR_MAYOR_CATCH_UP_PROMPT` unset or empty, which `install.sh` turns into the default;
- a catch-up prompt holding the default's text, or whose first word is `/mayor`.

## D1. The tests refuse the label; the scripts don't change

The refusal is in the two ways a test reaches the scripts, `scriptCommand` and
`guardInstallation`, so `install.sh` and `uninstall.sh` still take `air.supervisor` by
default. Weighed: a setting that makes a script refuse the real label, which is
production code for a test's sake and protects only a test that sets it. A test that
runs a script with its own `exec.Command` passes neither; review has to catch that.

## D2. The real label is refused in any case, and so is any path

macOS's file system ignores case by default, so under `Air.Supervisor` the scripts
would reach the real agent's plist and logs. They build those paths from the label, so
`./air.supervisor` would too (review round 1, F1, and O1).

## D3. The real defaults are watched on copies of the scripts

No test may run `install.sh` with a real value, even against the stand-in `launchctl`,
so the test of the defaults runs copies that name stand-ins where the scripts name the
real label, mayor, prompts and Remote Control command; of the catch-up prompt, only the
words that set a session to the mayor's work are renamed. Weighed: matching the scripts'
text, which shows no behavior.

## D4. The guard removes the stand-in mayor it stopped

The bead's note: after a killed live run, `uninstall.sh` stops the stand-in mayor and
claude still lists it. The guard then runs `claude rm` on the session the supervisor
recorded. `uninstall.sh` keeps the real mayor listed, as before.

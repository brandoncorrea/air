# air-zdp — supervisor tests fail their 5 s waits when the machine is busy

## D1. The cause: a 5 s wall clock on chains of processes, and stops during the first check

Each wait in `supervisor/supervise_test.go` waits for a chain of processes: forks of a shell,
`jq` and the stand-ins. A Mac starts one in about 15 ms when only external load is busy. With
the package's tests running too, at loads of 40 to 100, it took a tenth of a second to three
seconds. Two kinds of chain overran 5 s:

- **A stop.** The supervisor finishes the check of the mayor in progress before it exits
  (air-tq7.11 D8). In 5 of the 12 tests, SIGTERM came before the first check had recorded the
  mayor, in all three timed runs on master, so the stop waited out that check. It starts the
  mayor in 47 processes. At loads of 42 to 100 it took 12 to 25 s, and stops took up to 33 s.
- **What the test waits for.** Two of the mayor's checks are some 60 processes. Five runs of
  Remote Control took up to 42 s.

air-tq7.37 lengthened both of the mayor's chains. The fewest processes in 50 runs of
`keep-mayor.sh` against the stand-ins went from 32 to 47 for a check that starts the mayor, and
from 11 to 14 for one that finds it running. The claude
stand-in rewrites its sessions on every listing, `running_mayors` runs in a subshell, and a
start lists the sessions again. Its 10 s look after a resume played no part: no supervise test
resumes a mayor, and `TestSuperviseChecksTheMayorEveryTwoMinutes` finds every pause is 120.

## D2. The supervisor tests run offline unless a test is about the mayor

`startSupervisor` takes the network down, so each check of the mayor ends at once in two
processes. The two tests about the mayor bring it online with `online`. Offline, no stop under
load took more than 2.5 s. Weighed:

- **A sleep stand-in that holds the supervisor's pause,** so a test's supervisor waits between
  checks as the installed one does. The stand-in can't tell that pause from Remote Control's:
  both are 120 s.
- **Starting each test with a running mayor recorded.** Each check would still be 14
  processes, and the test of the mayor's checks would no longer show the supervisor starting
  one.

## D3. soon is a minute, from the longest wait measured under load

Offline, the wait for two of the mayor's checks still missed 5 s in 2 of 5 runs at loads of 45
to 65. That wait and the waits for Remote Control's runs wait for the test's own subject, so
only a longer wait fits them. The longest measured, five runs of Remote Control, took 42 s with
16 busy loops on top of other projects' load, in a run that began at a load of 53 and ended at
98. A minute covers it. A broken behaviour now takes a minute to fail, not 5 s. Weighed:

- **A bound scaled to the machine's pace when the wait starts.** The load nearly doubled within
  one run.
- **Failing only once the supervisor stops making progress.** A broken supervisor that keeps
  looping would run on until go test's own timeout.

## D4. A stop gets launchd's 20 s

`stop` waits `exitTimeout`, 20 s, not soon: launchd kills a job 20 s after SIGTERM
(air-tq7.11 D8). A supervisor slower than that would be killed partway through a check. A
minute would let a test pass a stop that launchd would cut short.

## D5. The stand-in Remote Control runs 600 s

`runningRemoteControl` replaces "remote-control 60" wherever a test needs Remote Control to
keep running. With soon at a minute, a stand-in that a stop wrongly left running could end on
its own within the wait for the process group to empty. That passed a stop that kept Remote
Control alive in 1 of 4 runs under load. At 600 s it failed 4 of 4.

## O1. Orchestrator ruling, not the owner's

**air-0jo stays its own bead. Criterion 3 is judged on the waits.**

- Criterion 3 asks that the waits this bead bounds stop failing under load. Your five loaded runs after 24b2a5b (16 busy loops, load 57 to 73) had no failed wait, so it holds on that evidence.
- Run 4's assertion failure is a different cause: a race between the sleep stand-in's 0.05 s and Remote Control's refusal. It predates this branch (`20261217T073708Z-implementer-restart-race-c1396ca.log`, 1 in 40 on master). It fails a correct run; it can't pass a wrong one. So it doesn't make this branch loosen anything, unlike air-cpr's O1 and O3, which I folded in because the fix alone would have.
- In the handover, give all five runs as they are, run 4 included, with its log and a line naming air-0jo as its cause. Don't rerun to get a clean five.
- air-0jo is dispatched after this bead lands, since it will touch the same tests.

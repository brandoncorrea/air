# air-hkh — Under load, TestSupervisePausesBeforeRestartingRemoteControl passes a supervisor that never pauses before a restart

## D1. The test counts only the pauses of Remote Control's parent

The test counted every 120 s pause in `sleep.calls`, and the mayor loop pauses 120 s too.
Offline (air-zdp D2) its checks end at once, so whenever Remote Control's restarts ran slow
beside them, the mayor's pauses made up the count for a supervisor that never paused before a
restart. Now the sleep stand-in also logs each call to `sleep.calls.<pid>` of its parent, the
process that asked, and the Remote Control stand-in logs its parent's pid with each run. Both
parents are `keep_remote_control`: `pause` starts the sleep from the loop's own shell, and
Remote Control is its direct child, as the settle's stand-in already relies on (air-0jo D2).
The test reads that pid from a run and counts the pauses in its file. Were either ever not a
direct child, the test would find no pauses and fail a correct supervisor; it can't pass a
broken one. `supervise.sh` is unchanged. Weighed:

- **Counting the pauses between runs in one log.** Without knowing who paused, the mayor's
  pauses still fall between runs whenever Remote Control's restarts are slower.
- **Leaving out the supervisor's own pauses,** by its pid, which the test knows. It says who
  didn't pause, not who did, and from two files read at different moments it can count a mayor
  pause that came between the reads.
- **Writing the caller into `sleep.calls`.** The install and keep-mayor tests compare that
  file whole.
- **A pause in `keep_remote_control` the mayor loop doesn't share,** a length or a marker. The
  bead allows a change to `supervise.sh` only if the test can't otherwise see the pauses.

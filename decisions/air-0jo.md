# air-0jo — Under load, supervisor tests see a start logged before Remote Control refuses or fails

## D1. The cause: the settle's stand-in ends before a busy Mac has started Remote Control's

Once refused, `supervise.sh` starts Remote Control, waits `settle`, 60 s, and logs a start if
it has neither refused nor exited. The sleep stand-in ends that minute in 0.05 s. Under load,
forking and starting the Remote Control stand-in takes longer, so the supervisor looks before
the stand-in has refused or failed, and logs a start the real minute would never show. A
scratch copy of master whose Remote Control stand-in starts 0.3 s late failed both tests 5 of
5, on the bead's two assertions.

## D2. The settle's stand-in waits for the Remote Control started beside it

Asked for 60, the sleep stand-in waits until each other child of its parent has exited or come
up, then sleeps its moment. That parent is `keep_remote_control`, and while it settles, its
only other child is the Remote Control it has just started. `pgrep -P` finds it before it has
run a line. The stand-in leaves its own pid out: macOS's `pgrep` never lists it, but Linux's,
where CI runs these tests, does, and the stand-in would wait on itself. The Remote Control
stand-in adds its pid to `remote-control.up` once it neither refuses nor fails. The sleep
stand-in knows the settle by its 60, as the tests already do: the supervisor's other pauses have
children beside them that never come up. Weighed:

- **A longer moment.** Under load a start took up to three seconds (air-zdp D1), so any fixed
  time is still a race, and every settle would pay it.
- **Waiting in `supervise.sh` for Remote Control to exit or the settle to pass.** The race
  stays: the stand-in's settle still ends before a slow start.
- **Counting `remote-control.runs`.** A start that hasn't run its first line isn't in it yet,
  and more than one start can come between two settles.
- **Reading with `ps` whether Remote Control has gone on to `/bin/sleep`.** It works, but ties
  the sleep stand-in to how the other one runs; the pid file says it outright.

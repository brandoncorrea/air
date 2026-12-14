# air-qw0 — The live supervisor test passes without the supervisor replacing a killed mayor

## D1. Claude restarted the killed stand-in, because the kill landed partway through its turn

The stand-in in air-tq7.22's run (`files/20261214T215429Z-implementer-live-3ab1bd2.log`
in its mailbox) was killed after it ran its prompt's Bash command and before it replied.
Twelve seconds later its transcript got the message "this session was automatically
restarted after its process exited unexpectedly", and it went on to reply. That is
claude's own background supervisor. Its docs (agent view, "The supervisor process") say
a session that "exited unexpectedly while the supervisor is running" may be restarted,
and that one restarted after a crash "is told it was restarted" (v2.1.211). The air
supervisor's log has no resume line.

air-tq7.12 made the stand-in run a command and then reply, and the test kills it as soon
as the command's file appears. Before that, in air-tq7.11's runs, the stand-in only
replied "ok" and was killed after its turn. claude left it stopped, and `keep-mayor.sh`
resumed it at its next check, two minutes later.

## D2. The test kills its stand-in between turns, and requires the supervisor's log of the resume

The test waits for claude to list the stand-in idle, then kills it by its recorded pid.
After the kill it waits for the supervisor to log a resume of that session before it
checks that the session runs again. The log line tells the supervisor's resume from
claude's restart: had claude restarted the session, the supervisor would find it running
and log nothing, and the test would fail. Killed between turns, a session is left to the
supervisor, as one claude stops after an idle hour is. That stop is the case the
supervisor resumes for (air-tq7.11 O2).

Weighed: stopping the stand-in with `claude stop <id>`, which claude documents it won't
restart, and which is closer to the idle stop. It would no longer show a killed mayor
resumed, though, and the orchestrator's prompt says to stop the stand-in by its recorded
pid. claude doesn't document whether it restarts a session killed between turns. If that
changes, the log line means the test fails rather than passes.

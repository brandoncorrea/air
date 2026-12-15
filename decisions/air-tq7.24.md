# air-tq7.24 — The supervisor restarts Remote Control every 3 min while a terminal one serves the checkout

## D1. A refused start is logged once, and the supervisor keeps trying

Remote Control prints "This folder is already served by a terminal claude remote-control"
and exits 69 while a terminal one serves the folder. `supervise.sh` takes that line in the
log, past where the run began, as the reason, not the status: a 69 for another cause is still
a restart. After the first refusal it logs one line, starts Remote Control every
`interval` as before, and logs a start only once a run survives 60 s (`settle`) without
being refused, saying no terminal one serves the folder now. Weighed: checking less often,
which delays the fallback and adds a setting; and asking `claude` whether the folder is
served, which no command does.

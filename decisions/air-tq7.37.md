# air-tq7.37 — The supervisor starts a second mayor when the one it resumed comes up late

## D1. The listing, not the resume's exit status, says whether the mayor woke

After `claude --resume`, `keep-mayor.sh` lists the sessions at once, then every 10 s
until the session shows a pid or 60 s have passed, whatever the resume exited with: the
bead has a resume that fails and wakes the session all the same. Weighed: reading the
"woke session" note claude prints, which is text claude may change and says nothing of
when the pid shows; a longer bound, when the wakes logged took seconds. A resume slower
than the wait still ends in a second mayor: the start lists moments after the wait's
last look, too soon for D3's refusal to catch it. A bootout during the wait
kills the check with its supervisor 20 s after TERM, inside the uninstall's 30 s wait
(air-tq7.11 D8), and leaves the record naming the resumed mayor, which uninstall stops.

## D2. It looks every 10 s, not every 2 s

Nothing waits on how soon the check sees the mayor: the mayor runs either way. Each look
lists every session, and in the tests each pause is the stand-in `sleep`, which this Mac
stretches from 0.05 s to 0.2–0.3 s, more under load: 30 looks took a test that waits the
full minute to 20 s, and the package to 88 s. Weighed: a setting for the wait that
tests lower, as they do `AIR_MAYOR_MAX_AGE_SECONDS`. No one needs to vary it, and the
installed agent's plist lacks it, so `keep-mayor.sh` would hold the default anyway.

## D3. A start lists the sessions again and refuses while any session runs under the mayor's name

Any session, not only the recorded one: air-tq7.11 D3 leaves a mayor the owner started
alone, and two mayors dispatch the same beads whoever started them. The refusal logs the
running session's id and exits 0, since nothing failed, and the record keeps the session
it named. The start lists again because its caller's listing may predate a stop, after
which the stopped mayor would still read as running. A listing that fails there ends the
check with no mayor started. After a day-old mayor's stop, a listing that still shows it
running holds the start until the next check.

## D4. The claude stand-in lists a session without its pid for a set number of listings

A session's `listingsWithoutPid` counts the listings that show it without its pid, as
the launchctl stand-in's `stop-prints` counts the prints that still list a stopped agent.
`resume-fails` makes a resume exit non-zero having woken the session, and
`agents-fail-after-stop` fails every listing after a stop, as `agents-fail-after-resume`
does after a resume.

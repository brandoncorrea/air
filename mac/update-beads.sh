#!/bin/bash
# Brings the beads up to date with what air's cloud agents did. Run it in the main air
# checkout on the Mac. It is safe to run again: each step looks before it changes anything.
set -euo pipefail

from=origin/claude/project-thread-9lzdgy
git fetch --quiet origin
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bd dolt pull

field() { bd show "$1" --json | jq -r "(if type == \"array\" then .[0] else . end).$2 // \"\""; }

claim() { # bead
  if [ "$(field "$1" status)" = open ]; then
    bd update "$1" --claim --actor "cloud-$1"
    bd set-state "$1" phase=implementing --reason "cloud session" --actor "cloud-$1"
  fi
}

# Closes a bead whose squash commit is on master, and deletes its branches on GitHub.
landed() { # bead, cloud branch
  local commit branch
  commit=$(git log origin/master --format=%h --grep "^Bead: $1\$" | head -1)
  if [ -z "$commit" ]; then echo "$1: not on master yet"; return; fi
  if [ "$(field "$1" status)" != closed ]; then
    claim "$1"
    if [ "$(field "$1" assignee)" != merge-queue ]; then
      bd update "$1" --if-assignee "cloud-$1" --assignee merge-queue --actor merge-queue
    fi
    # A bead can land while a finished spike it depends on stays open for the owner's rulings.
    bd close "$1" --force --reason "merged as $commit" --actor merge-queue
  fi
  for branch in "queue/$1" "$2"; do
    if git ls-remote --exit-code origin "refs/heads/$branch" >/dev/null; then
      git push origin --delete "$branch"
    fi
  done
}

# Puts a spike's findings in its description, under the heading that says Pending.
findings() { # bead
  field "$1" description >"$work/old"
  git show "$from:findings/$1-findings.md" >"$work/findings"
  python3 - "$work/old" "$work/findings" "$work/new" <<'PY'
import sys
old, findings, new = sys.argv[1:]
goal = open(old, encoding="utf-8").read().split("## Findings")[0].rstrip()
text = goal + "\n\n" + open(findings, encoding="utf-8").read().strip() + "\n"
open(new, "w", encoding="utf-8").write(text)
PY
  claim "$1"
  if [ "$(cat "$work/old")" != "$(cat "$work/new")" ]; then
    bd update "$1" --body-file "$work/new" --actor "cloud-$1"
  fi
}

note() { # bead, text
  case "$(field "$1" notes)" in
    *"$2"*) ;;
    *) bd note "$1" "$2" --actor orchestrator ;;
  esac
}

# Files a bead unless one already has this title.
file() { # title, then bd create's flags
  local title=$1
  shift
  if [ -z "$(bd list --all --limit 0 --json | jq -r --arg t "$title" '.[] | select(.title == $t) | .id')" ]; then
    bd create "$title" --actor orchestrator "$@"
  fi
}

# Puts a bead aside until the owner takes it up again.
defer() { # bead, reason
  if [ "$(field "$1" status)" = open ]; then
    bd defer "$1" --reason "$2" --actor orchestrator
  fi
}

landed air-d1x.2 claude/project-thread-qhqzn1
landed air-d1x.5 claude/project-thread-5st1zg
landed air-lny.4 claude/project-thread-lohdij
landed air-4qj claude/project-thread-2n8w9y
landed air-q7p claude/project-thread-qr4jal
landed air-d1x.6 claude/project-thread-v5fugs
landed air-d1x.3 claude/project-thread-yyft21
landed air-rdl claude/project-thread-2nx0v2
landed air-d1x.1 claude/project-thread-e5a9hs
landed air-d1x.7 claude/project-thread-avbecq
landed air-d1x.4 claude/project-thread-0p677r
landed air-lny.1 claude/project-thread-zywet0
landed air-lny.2 claude/project-thread-w7tbf5
landed air-wx3.1 claude/project-thread-ezd2gi
landed air-wx3.2 claude/project-thread-llu9j4
landed air-d1x.8 claude/project-thread-ksyg36

findings air-1md.1
findings air-1md.2
findings air-1md.3
findings air-1md.16

note air-d1x.5 "D1 can change what a client is told: times our own code forgets to set read as possibly in effect. See decisions/air-d1x.5.md."
note air-d1x.7 "Reject an airspace whose schedule is not in effect at other times and whose windows all fall outside its effective window: it would never be in effect (air-d1x.5 D4)."
note air-d1x.7 "D4 and D5 change what a client is told, by failing a record rather than serving it: one never in effect, or one with no lateral boundary, effective date or start. See decisions/air-d1x.7.md."
note air-lny.2 "The search contract suite needs a case for boxes that meet at ±180°, so both stores agree: see decisions/air-d1x.2.md, D3."
note air-lny.3 "The minimum counts must catch an answer cut short that had neither a length nor chunks, which the fetch client can't detect: see decisions/air-lny.4.md, D3."
note air-ja0.1 "air-1md.16's findings give the text for the gap (Q4). The owner ruled on 2026-12-23 that parks stay out of the first release, and every answer says park rules aren't covered."
note air-lny.5 "Bound the time a whole load takes, its boundary checks included: a hostile ring within the size limits could take minutes to check (decisions/air-d1x.3.md, D6)."
note air-lny.1 "An edition goes stale the instant the next takes effect, and the next cannot be loaded before then. Fetch it ahead and load it at that instant, or every cycle starts with 503s until the next poll (air-d1x.8, review round 1)."
note air-lny.5 "An edition goes stale the instant the next takes effect, and the next cannot be loaded before then. Fetch it ahead and load it at that instant, or every cycle starts with 503s until the next poll (air-d1x.8, review round 1)."
note air-lny.3 "Reject a load where two airspaces share an ID (air-d1x.7)."
note air-1md.9 "A shape that cannot be densified safely, and a subtracted part too thin to leave anything, both come back as errors: decide what each does to the answer (decisions/air-d1x.4.md, D5)."
note air-1md.9 "Distinguish a TFR's areas by name and issue date when building their IDs (air-d1x.7)."
note air-1md.9 "A ceiling zero feet above the ground is an error, so handle HEI 0 FT before building one (decisions/air-d1x.1.md, D5)."
note air-1md.11 "air-d1x.3 rejects the 13 records with self-touching rings (its D3). The owner decides whether to repair them or leave them out."
note air-1md.9 "A subtracted area (SUBTR) is densified on the safe side but not yet subtracted: LateralBoundary needs a method for it (decisions/air-d1x.4.md, D6). Drop a TFR's closing point, since an edge to its own start is rejected."
note air-szq.1 "Rounding to six decimals lets a densified curve's true edge out by up to 6 cm (decisions/air-d1x.4.md, D7)."
note air-lny.5 "Ask the source again before swapping in an edition fetched ahead: its age counts from the instant it is given, so old data would read as just checked (decisions/air-lny.1.md, D5)."
note air-lny.5 "A 304 needs a method on the store that restarts a snapshot's age, since a stale snapshot cannot be read back (decisions/air-lny.1.md, D6)."
note air-lny.5 "Retry a swap the store refuses because the edition has not taken effect (decisions/air-lny.1.md, D5)."
note air-lny.3 "This needs the thresholds and the last load's count from the store, even when that load is stale (decisions/air-lny.1.md, D6)."
note air-lny.3 "The store does not check that a snapshot's airspaces name the source it is swapped in under (air-lny.1)."
note air-1md.4 "Each minimum count must be 1 or more, so a source that is rightly empty at times cannot be registered. Is there one? (decisions/air-lny.1.md, D4)"
note air-wx3.3 "A store that reads in batches needs a batch size its test can lower below 10 (decisions/air-lny.2.md, D1)."
note air-wx3.3 "Add !internal/**/*.sql to .dockerignore, or the image build fails once cmd/air imports internal/postgis (air-wx3.1)."
note air-wx3.3 "Reading the 93,031-position coastline alone took 117 ms from PostGIS, over the 100 ms a request may take (air-wx3.2)."
note air-wx3.3 "Refuse an empty connection string: postgis.Migrate(\"\") connects to the machine's default Postgres (air-wx3.1, review)."
note air-wx3.2 "The airspaces table has only an ID and a lateral boundary, and its migration can still be edited (decisions/air-wx3.1.md, D4)."
note air-wx3.4 "Measure with schedules: reading 1,000 airspaces takes 19 ms without them and 79 ms with six windows and six sets of recurring hours each (air-wx3.2, review round 2)."
note air-ja0.4 "Add a way to read a source's coverage from the store, and check it before searching (air-lny.2, review round 1)."
note air-wx3.2 "Export a way to read a Snapshot's load, or a PostGIS store cannot judge freshness (air-lny.2, review round 1)."
note air-wx3.2 "The PostGIS store must also refuse a load dated after now, as the memory store does (air-lny.1)."
note air-ja0.4 "Snapshot does not expose its edition or load time yet, and an empty answer has to state them (air-lny.1)."
note air-ja0.7 "Snapshot does not expose its edition or load time yet, and an empty answer has to state them (air-lny.1)."
note air-1md.9 "Inscribed answering \"lateral boundary has no polygons\" means there is nothing to subtract (air-d1x.4)."
note air-lny.3 "Reject repeated IDs before Swap does, so the load fails with its own reason (air-lny.2)."
note air-ja0.5 "Nothing exposes a snapshot's identity yet, and a page token needs one (air-lny.2)."
note air-wx3.2 "Return ErrRepeatedID from a unique key (air-lny.2)."
note air-wx3.3 "Test the meridian at both 180 and -180, and check ctx at each row (air-lny.2)."
note air-1md.9 "Without returns an error for a part that covers the whole area and for shapes it cannot cut safely: decide what each does to the record (decisions/air-d1x.10.md, D3)."
note air-1md.9 "Subtract an Inscribed part from a Grown area with Without. A shared arc leaves slivers that the limit of 20 polygons can reject, and a TFR loader should set PositionsPerRing well under its default (air-d1x.10's handover)."
note air-1md.11 "Build the ID from Airspace as well as FAA_ID and geometry: the Joint Base Charleston pair differs only in Airspace (air-d1x.7)."
note air-1md.11 "An airspace needs an effective date and a start, and DoD_Mar_13 has neither, so settle what to say before loading it (decisions/air-d1x.7.md, D5)."
note air-ja0.1 "An airspace with no lateral boundary or no effective date is an error, which blocks 17 of the 49 sampled TFRs until Q3 says how to serve them (air-d1x.7)."
note air-1md.4 "The findings of air-1md.1 (editions), air-1md.2 (a suggested minimum of 20 TFRs) and air-1md.3 bear on this."
note air-1md.5 "air-1md.1's findings, For other beads, cover the shared quota, back-off and response sizes."
note air-1md.7 "The FAA often writes 2359 for the end of the day: read it as 24:00 (air-d1x.6)."
note air-1md.7 "air-1md.1's findings count the TIMESOFUSE forms; air-1md.3's say AIXM has structured schedules."

if [ "$(field air-1md.3 status)" != closed ]; then
  bd close air-1md.3 --reason "Measured. The owner deferred class and special use airspace: see its findings." --actor cloud-air-1md.3
fi

file "ui/image.test.ts leaves a hung docker running, and its container and image behind" \
  --id air-34z --type bug --priority 3 --labels ui --deps discovered-from:air-q7p \
  --description "A docker call that hangs fails its test at 60 s, but the docker process keeps running, and so may its container and image (air-q7p's handover)." \
  --acceptance "- A docker call that never exits fails its test within the test's limit and leaves no docker process, container or image behind, shown by hand.
- make -C ui image-check passes."
landed air-34z claude/project-thread-lhxt9c

file "A caller's slice can change a schedule after it is built" \
  --id air-d1x.9 --type bug --priority 2 --deps parent-child:air-d1x,discovered-from:air-lny.1,blocks:air-1md.9 \
  --description "NewSchedule and NewRecurringHours keep the slice passed with ..., so a loader that reuses it would change airspaces already in a snapshot (found by air-lny.1's reviewer)." \
  --acceptance "- Changing the slice after either constructor returns changes neither the schedule nor the recurring hours, each with a test seen failing first."
landed air-d1x.9 claude/project-thread-c591ji

file "make mutate mutates test support that .gremlins.yaml excludes" \
  --id air-k4m --type bug --priority 3 --deps discovered-from:air-wx3.2 \
  --description "mutation/changed.sh passes gremlins each changed package, and gremlins matches exclude-files against the path inside it, so test/ never matches a package whose own folder ends in test. air-wx3.2 marked five lines //nomutant to get past it (its D7)." \
  --acceptance "- A change to a package whose folder ends in test is not mutated by make mutate, as in make mutate-all, shown by a test that fails first.
- A changed package that isn't test support is still mutated.
- The five directives air-wx3.2 added in snapshottest are gone, and make mutate passes."
claim air-k4m

file "Subtract one lateral boundary from another" \
  --id air-d1x.10 --type task --priority 2 --deps parent-child:air-d1x,discovered-from:air-d1x.4,blocks:air-1md.9 \
  --description "A TFR can leave part of its area out (SUBTR, FDC 6/4136). air-d1x.4 densifies that part on the safe side, but nothing subtracts it (decisions/air-d1x.4.md, D6)." \
  --acceptance "- A part inside the area leaves a hole, one across its edge cuts it, and one through its middle leaves two polygons, each asserted by its exact coordinates.
- A part that only touches the area, or lies outside it, leaves it unchanged.
- A part that covers the whole area is an error, never an empty boundary.
- The result passes the checks every lateral boundary passes, and never leaves out ground the part doesn't cover."
landed air-d1x.10 claude/project-thread-27ie4l

# The owner, 2026-12-23, on the ArcGIS boundaries: "we'd be serving estimations rather than
# true boundaries. I'd rather not serve this data than serve it poorly. Let's defer for now".
deferred="The owner deferred class and special use airspace on 2026-12-23: the FAA's ArcGIS boundaries are estimates, and they would rather not serve them than serve them poorly."
for bead in air-1md.{6,7,8,17,18,21,22} air-ylh.{11,12,13,14,15,16}; do
  defer "$bead" "$deferred"
done
note air-ja0.1 "The owner deferred class and special use airspace on 2026-12-23, so every answer must say that it doesn't cover them (Safety Rule: unknown is never empty)."

bd dolt push
echo "Done."

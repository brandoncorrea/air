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
    bd update "$1" --if-assignee "cloud-$1" --assignee merge-queue --actor merge-queue
    bd close "$1" --reason "merged as $commit" --actor merge-queue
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

# Prints the id of the bead with this title, filing it first if there is none.
file() { # title, then bd create's flags; the description is on stdin
  local title=$1 id
  shift
  cat >"$work/body"
  id=$(bd list --all --limit 0 --json | jq -r --arg t "$title" 'map(select(.title == $t))[0].id // ""')
  if [ -z "$id" ]; then
    id=$(bd create "$title" --body-file "$work/body" --silent --actor orchestrator "$@")
  fi
  echo "$id"
}

landed air-d1x.2 claude/project-thread-qhqzn1
landed air-d1x.5 claude/project-thread-5st1zg
landed air-lny.4 claude/project-thread-lohdij
landed air-4qj claude/project-thread-2n8w9y
landed air-q7p claude/project-thread-qr4jal
claim air-d1x.6

findings air-1md.1
findings air-1md.2
findings air-1md.3
findings air-1md.16

note air-d1x.5 "D1 can change what a client is told: times our own code forgets to set read as possibly in effect. See decisions/air-d1x.5.md."
note air-d1x.7 "Reject an airspace whose schedule is not in effect at other times and whose windows all fall outside its effective window: it would never be in effect (air-d1x.5 D4)."
note air-lny.2 "The search contract suite needs a case for boxes that meet at ±180°, so both stores agree: see decisions/air-d1x.2.md, D3."
note air-lny.3 "The minimum counts must catch an answer cut short that had neither a length nor chunks, which the fetch client can't detect: see decisions/air-lny.4.md, D3."
note air-ja0.1 "air-1md.16's findings give the text for the gap (Q4). The owner ruled on 2026-12-23 that parks stay out of the first release, and every answer says park rules aren't covered."
note air-1md.4 "The findings of air-1md.1 (editions), air-1md.2 (a suggested minimum of 20 TFRs) and air-1md.3 bear on this."
note air-1md.5 "air-1md.1's findings, For other beads, cover the shared quota, back-off and response sizes."
note air-1md.7 "air-1md.1's findings count the TIMESOFUSE forms; air-1md.3's say AIXM has structured schedules."

file "Load the national defense TFR areas or state the gap" -t task -p 2 --parent air-1md \
  --labels human --deps discovered-from:air-1md.1 \
  --acceptance "- The owner has chosen between loading the layer and stating the gap.
- If it loads, a loader bead is filed with the source's maximum age, coverage and minimum count." <<'B'
The FAA's `National_Defense_Airspace_TFR_Areas` holds 8 areas in effect by NOTAM, and no
bead covers it. They have no vertical limits. `Boundary_Airspace` has 8 national defense
TFR areas too. See air-1md.1's findings, What this bead didn't ask, and air-1md.16's.
B

scenarios=$(file "Scenarios: special air traffic rule areas" -t task -p 2 --parent air-1md \
  --labels scenarios,human --deps discovered-from:air-1md.16 \
  --acceptance "Approved scenarios are in acceptance/ and listed in acceptance/pending (.claude/skills/acceptance/SKILL.md)." <<'B'
The owner ruled on 2026-12-23 that the 40 special flight rules areas load in the first
release, in their own collection. To settle: the collection's name, the Grand Canyon's
ceiling (14 CFR 93.301, not the layer), Luke AFB as possibly in effect, National Security
Areas named in the gap, and an answer over Washington's Flight Restricted Zone. See
air-1md.16's findings.
B
)

steps=$(file "Step the special air traffic rule scenarios" -t task -p 2 --parent air-1md \
  --labels steps --deps "$scenarios,air-ja0.1,air-nvi.4" \
  --acceptance "Every scenario approved in $scenarios is stepped, listed in acceptance/pending, and fails because its behavior is missing, with a message a reader can act on (docs/briefs/test-author.md). make record covers every layer they read." <<B
Steps for the scenarios $scenarios approves, on recorded layers (air-nvi.4), so each fails
for the right reason until the loader makes it pass.
B
)

file "Load special air traffic rule areas" -t task -p 2 --parent air-1md \
  --deps "$steps,air-1md.3,air-1md.4,air-1md.5,air-lny.5" \
  --acceptance "- Only SATA records load, and a failed or empty filter fails the load.
- GLOBAL_ID is the source's identifier, and the edition comes from the item's effective dates.
- STD with FL becomes a flight level, and TNI and TI are kept apart.
- Grand Canyon ceilings follow the owner's ruling.
- A RMK schedule is possibly in effect, with its text.
- Wired into cmd/air, asserts the exact coordinates of a captured record, and has a fuzz target on each decoder." <<'B'
`Boundary_Airspace`, `TYPE_CODE='SATA'`: 40 records in the 29 Oct 2026 edition, from
14 CFR Part 93. See air-1md.16's findings.

- **Maximum age:** 57 days from the edition's effective date, the 56-day cycle plus a day.
  Settle it with the class and special use layers in air-1md.4.
- **Coverage:** the Part 93 areas the FAA charts in the United States. Not every Part 93
  rule has a record.
- **Minimum count:** 40. Fail the load below it.
B

file "Decide where offshore Class A and CLASS_E7 load from" -t task -p 1 --parent air-1md \
  --deps "blocks:air-1md.6,discovered-from:air-1md.16" \
  --acceptance "- The two layers are compared by name and shape, with counts.
- The records load from a named layer, or the gap is stated." <<'B'
`Boundary_Airspace` has 24 `CLASS_A_OFFSHORE` and 78 `CLASS_E7` records that
`Class_Airspace` doesn't appear to hold, so air-1md.6 would miss them. See air-1md.16's
findings.
B

bd dolt push
echo "Done."

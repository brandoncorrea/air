# Judgment Calls

Each bead logs its judgment calls in its own file, `decisions/<bead>.md`, on the branch
that makes them. No two branches write the same file, so these never conflict.
`DECISIONS.md` keeps the owner's rulings, what the orchestrator decided for the owner,
and the orchestrator's own calls that belong to no bead (J-numbers).

## The File

```markdown
# air-abc — <the bead's title>

## D1. <The call, in a few words>

What was decided, why, and what else was weighed.

## D2. …
```

- **Cite a call** by bead and number: "air-abc D2". A call that changes an earlier one
  names it.
- **A call that changes what a client is told about airspace** says so, and is noted on
  the bead too, so it reaches the owner (`CLAUDE.md`, What Takes Precedence).
- **An orchestrator's ruling** (`O1`, `O2`, …) arrives in the mailbox. The implementer
  copies it here, credited to the orchestrator and never to the owner, so it lands with
  the change.

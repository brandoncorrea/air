# Documentation

Every line costs its reader time, so it earns its place or goes. That holds for docs,
comments, API descriptions, commit messages and handoffs alike.

## What Earns a Line

1. A reader would get something wrong without it.
2. It matters for what they came to do.
3. It's true today.
4. It's said once. Anywhere else, link to it.

## What to Cut

- **What the project shows on its own,** like the language it's written in.
- **History and general knowledge:** what GeoJSON is, how a library works inside.
  Document what's particular to this repo or to the thing you're documenting.
- **What the code does, or how,** down to a comment that restates a name
  (`// NewFoo creates a Foo`). Read the code instead: a description goes stale the
  day the code changes, and nothing tells its reader.
- **What state the code is in** ("most tests are white-box"). State the rule instead.
- **Why something changed.** The old version is gone; its commit message holds the why.
- **Story:** background, rationale essays, an introduction ("This document
  describes…"), a closing summary.
- **Words that date it:** new, now, currently, recently.

## How to Write

- **Let the code say it first.** Rename or refactor until it explains itself, and
  comment only what no name or structure can carry, like why an order matters in a
  race, or where a magic number came from.
- **Cite the specification a line implements,** beside it:
  `// RFC 7946 §3.1.6: holes are clockwise`.
- **Write short, imperative rules,** one line where one will do. People skip long text; if
  you wouldn't read it, nobody will. Give a reason only when the rule alone would be misread.
- **Shorten a doc before you structure it.** Make what's left scannable, as a
  typographer would: a list over a paragraph, a bold lead on each item, and a heading
  only where a reader jumps.
- **Name the code to use** (a function, a command, a file) rather than describe how it
  works. A renamed name breaks loudly; a stale description doesn't.
- **Make an invented name look invented** (`example.com`, `Foo`), or use a real one. A
  plausible fake in our own packages reads as code that exists.
- **A TODO never stands in for validation or error handling;** that's a defect to fix now.
- **Put each note where its reader looks:**
  - A non-obvious why: a comment beside the code.
  - A rule: `docs/standards/`. Only what every task needs goes in `CLAUDE.md`, because
    detail there crowds every task's context.
  - A word's meaning: `docs/GLOSSARY.md`.
  - Setup and configuration: `README.md`.
  - Why a change was made: its commit message.
  - A judgment call: `decisions/<bead>.md`. An owner's ruling: `DECISIONS.md`.
- **Link a new doc from the Standards table in `CLAUDE.md`,** with when to read it. A
  doc nobody finds is dead.

## When to Update

- **In the same change that makes a doc wrong or incomplete:** a renamed function, a new
  command, a changed rule.
- **Never edit a standard to fit your work.** When your work departs from one, or one
  looks wrong, say where and why at handoff.

## Commits and Handoffs

- **Commit each test cycle as it completes,** with the test that drove it. A branch
  is squash-merged, so its handover's subject, led by the bead id, is the subject
  `master` keeps.
- **A subject names the change in the glossary's words:** "Answer 503 when a source is
  stale", not "Update the handler".
- **A commit body carries only a why** that the subject can't.
- **A handoff for a small change gets no headings, checklists or recap of the diff.**
- **Read every line before you hand it off,** and delete what you wouldn't read
  yourself. Padding says nobody did.

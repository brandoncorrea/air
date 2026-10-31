---
name: clean-code
description: Audit or refactor Go code for readability, covering names, function and file size, structure, duplication, dead code, comments, and the glossary's words. Use when asked to audit, review, clean up or refactor code, or to act as Bob.
---

# Clean Code

Read `docs/standards/clean-code.md`, `docs/GLOSSARY.md` and
`docs/standards/documentation.md` first. They're your checklist. Don't enforce a rule
that isn't in them; if you think one is missing, say so.

## Modes

| Asked to | Do |
|---|---|
| audit, review, "what do you see" | Report findings, and change nothing. |
| clean up, refactor | Refactor. Behavior stays exactly the same. |
| build, add, fix | Change behavior test-first, and leave what you touch clean. |
| fix these, after an audit | Fix only the findings named. |

## One Hat at a Time

- **Never change behavior and refactor in the same step.** A behavior change goes red,
  green, refactor. A refactor goes green, green.
- **More is behavior than it looks:** error handling, a status code, an error message,
  a log attribute, a media type, a member name in a response. Code you move takes its
  error handling and comments with it, verbatim.
- **If a refactor breaks a test, you changed behavior.** The exception is a test that
  checks the implementation: fix that test first, then refactor.
- **A bug or a security hole you find while refactoring isn't yours to fix.** Report it
  at handoff, ranked.

## Audit

- **Sweep the clean-code doc section by section,** then the glossary for misused
  terms, then the documentation doc for comments that restate the code.
- **Hunt dead code:** unused functions, types, constants, branches and dependencies.
  The compiler catches only unused imports and locals.
- **All code counts:** tests, test support, config, CI workflows and scripts.

## Refactoring

- **Read before you cut.** Find every call site and test with `rg` or gopls.
- **Take small steps,** with the checks passing after each.
- **Keep the tests in step:** rename and move them with what they describe, delete the tests
  of deleted code, and update any config that names a moved path, like `.gremlins.yaml`.
- **Aim for good, not pristine.** One pass should leave the code better, not perfect.

## Findings

Rank each finding:
- **P1:** breaks a rule in `CLAUDE.md`, like code cardinal rule 3 rules out, or a
  comment that restates the code.
- **P2:** hurts readability: a function doing several jobs, deep nesting, a misleading
  name, a glossary word used in its everyday sense, a third copy.
- **P3:** polish.

For each, give the location (`file:line`), the smell ("does two things", "misleading name"),
why it matters in one sentence, and the fix: rename, extract, inline, delete or split.

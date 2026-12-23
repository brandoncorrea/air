# Review Protocol

Every change from an agent is reviewed by a separate agent before it can merge.
There are no exceptions for small changes, config or docs.

Two things reach `master` without review, because neither is an agent's assigned work:
approved scenarios, committed by the acceptance session with the owner present, and the
orchestrator's own process docs (`CLAUDE.md` apart from its Safety Rules,
`docs/orchestration.md`, `docs/mail.md`, this file, `docs/briefs/`, `decisions/README.md`,
`.claude/skills/acceptance/`, `.claude/skills/mayor/` and its own entries in
`DECISIONS.md`, with any line in another doc that a change to them makes wrong), which
the orchestrator reports to the owner when it changes them.

## The Two Roles

- **The author,** an implementer or a test-author, wrote the change and owns fixing it.
- **The reviewer** is a different agent with fresh context. It never edits the branch.
  Its job is to find what is wrong, not to confirm that things are right.

The mayor starts each reviewer. The two talk directly, through the bead's mailbox
(`docs/mail.md`), and a merging agent lands the change only after a PASS
(`docs/briefs/merger.md`).

## What the Reviewer Checks

The reviewer runs the checks itself and does not take the author's word for them.

1. **The bead.** Does the change do everything the bead asked, and nothing it didn't?
   For each acceptance criterion: how was it verified? For each scenario the bead names:
   does it pass, and has its id left `acceptance/pending`? A change to what a client is
   told, or a person sees in the UI, that no scenario covers is a MAJOR finding (R34).
2. **Correctness.** The Safety Rules first: unknown answered as empty, a vertical value
   without its unit and reference, input reaching the domain unvalidated, GeoJSON that
   breaks RFC 7946, a field the service owns set by a request. Then bugs, unhandled edge
   cases, broken error paths, dead code, data races and goroutine leaks
   (`docs/standards/airspace-data.md`).
3. **Tests.** A unit test for every behavior added or changed, including one a scenario
   also covers. Tests that check behavior, not implementation. No duplicates of
   existing tests. Then mutations: read the implementer's runs (`make mutate`, and
   `make -C ui mutate` for `ui/`), confirm they passed, and check each `//nomutant` and
   `// Stryker disable` directive the change adds (`docs/standards/testing.md`); a shell
   script, or anything in `ui/` outside `ui/src`, which the runs can't mutate, needs the
   implementer's hand sweep. Read the
   branch's commits too: each behavior's test should arrive with or before the code that
   makes it pass (`CLAUDE.md`, Cardinal Rule 2). Check it by running a commit's tests
   against the code before that commit: they should fail. If they don't, or the commits were
   plainly cut from finished work, tell the orchestrator in your report. It is not a
   finding, because the author can't repair history. The orchestrator decides whether
   the work is accepted and tells the owner how often it happens.
4. **Steps,** in a `steps` bead: each scenario fails for the reason the handover
   gives, with a message a reader can act on, and no step can pass while the
   behavior is missing (`docs/standards/testing.md`, Acceptance Tests).
5. **Clean code.** `docs/standards/clean-code.md` and `docs/GLOSSARY.md`, with
   duplication first: search the codebase (`go doc`, `rg`) for code that already does
   what the new code does.
6. **Security and performance,** where the change touches a handler, input, a source,
   a response, a log, a query or a cache (`docs/standards/security.md`,
   `docs/standards/performance.md`).
7. **House rules.** The Cardinal Rules, the rules for implementing agents and the
   protected paths in `CLAUDE.md`, and an entry in `decisions/<bead>.md` for every
   judgment call.
8. **The gates themselves.** A change to anything that enforces these rules or decides
   what is deployed: CI workflows, `Makefile`, `.golangci.yml`, `.gremlins.yaml`,
   `mutation/`, the mutation lock (`cmd/mutationlock/`, `internal/mutationlock/`), the
   protected-paths check (`cmd/protectedpaths/`, `internal/protectedpaths/`), the
   lint-config test (`internal/lintconfig/`), `go.mod`, a `go.mod` or `go.sum` in a
   folder, any `.gitattributes`, `ui/`'s Makefile, package files and lint, type-check
   and test configs, `ui/mutation/`, the Dockerfiles and `.dockerignore`s,
   `ui/nginx.conf`, the acceptance harness, `acceptance/pending`. Each one must be asked
   for by the bead or
   justified in the handover. Check that it doesn't loosen a gate for the code beside
   it. The protected-paths check refuses a `go.work`, a `go.work.sum` and anything
   under a `vendor/` folder, wherever they are: a `go.work` replace is CLAUDE.md rule
   9's `replace` by another name. Below the root, it refuses a `.mcp.json` and anything
   named `.claude` or under a folder of that name, whatever the labels. It refuses any
   submodule (a gitlink) and any `.gitmodules`, wherever they are.

Reviewers cite the rule a finding breaks: a bead criterion, a scenario, a Safety Rule,
or a section of a standard. Do not enforce rules that aren't written down. If a rule
seems to be missing, tell the orchestrator.

The owner's reviewer roles map onto this list: Penny (2, 3, 4 and security) and Bob (5).
The skills in `.claude/skills/` audit against the same standards.

## Findings

Each finding has a severity:

- **CRITICAL:** must fix. A broken Safety Rule, a wrong answer about airspace, lost data,
  an edited protected path, a test weakened to pass, a gate loosened without the bead
  asking for it.
- **MAJOR:** must fix or win the argument. Wrong results in some case, a missing test
  for a behavior, an unjustified mutation survivor, duplicated code, a function or file
  that plainly does more than one thing.
- **MINOR:** should fix. A vague name, a comment that explains what instead of why, a
  small inconsistency with nearby code.

Each finding gives the file and line, what is wrong, the rule it breaks, and a specific
suggested fix.

## Grade and Verdict

| Grade | Meaning | Verdict |
|---|---|---|
| A | No findings | PASS |
| B | MINOR findings only | FAIL; PASS in the next round, once each is fixed, rebutted or filed as a bead |
| C | MAJOR findings | FAIL |
| D | CRITICAL findings | FAIL |

## The Conversation

It happens in files in the bead's mailbox, so there is a record (`docs/mail.md`).

1. **The reviewer writes a review:** the grade, the findings numbered `F1`, `F2`, …, and
   the verdict.
2. **The author answers every finding,** by number. Each answer is one of:
   - `FIXED` with the commit that fixes it
   - `REBUTTAL` with the reason the finding is wrong, or the fix would make things
     worse. Reasons cite the bead, a scenario, a standard, or evidence such as a test
     run.

   No finding is skipped.
3. **The reviewer answers every rebuttal:** `ACCEPTED` (finding withdrawn) or `HELD`
   (why the rebuttal doesn't answer it). It re-checks every `FIXED`, and writes a new
   grade and verdict. New findings are allowed on changed lines, or anywhere if they are
   CRITICAL or MAJOR.
4. **Repeat** until the verdict is PASS.

Argue from evidence. Either side can be wrong, and conceding a good point is expected.
Conceding to end the argument is not: a reviewer who withdraws a finding it still
believes, or an author who "fixes" something it believes was right, has made the code
worse and hidden why.

## Deadlock

If a finding is still `HELD` after three rounds, each side writes a final position in one
paragraph and the orchestrator decides. If the disagreement is about what the service
should answer, and not how the code should do it, the orchestrator takes it to the
owner.

## After PASS

The mayor sends the bead to the merging agent, which checks it on `master` with the
branch squashed in, lands it and closes the bead (`docs/briefs/merger.md`). A commit
added after the PASS needs the reviewer to look again.

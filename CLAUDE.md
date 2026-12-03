# CLAUDE.md

An open-source service that serves airspace. Clients decide where aircraft
may fly from what this service returns, so a wrong answer is a safety failure.

## Cardinal Rules

1. **One task at a time.** Do the task you were given, in small steps, and refactor
   only what it touches. Note anything else you find for the handoff rather than
   fixing it.
2. **Test first.** Start every behavior change, and every bug fix, with a test you've
   watched fail; for code that already works, break it briefly to see the test fail.
   Make it pass with the simplest change, then refactor while green. Write only tests
   that catch a bug no other test would (acceptance scenarios have their own rule in
   `docs/standards/testing.md`), and never skip, delete, loosen or retry a failing or
   flaky test to get green: fix the cause, and say what it was at handoff.
3. **Keep it simple.** Extract duplication only at its third copy. Make a value
   configurable only when it has to vary, and give the setting a safe default. Add no
   handling for a condition no code path can reach (a test that injects it doesn't
   count), and no code that only quiets a linter.
4. **Craft every change; working isn't done.** Write code that reads well: names that
   say what things are, functions that do one thing, no dead or commented-out code.
   Then polish before handoff: reread your diff as I will, and finish what it touches,
   from edge cases to error messages. Polish what you built; don't add to it.
5. **Be terse.** Comment only a non-obvious why (usually a warning against a plausible
   wrong edit), the specification a line implements, or a TODO, in one line where one
   will do. Don't create docs, READMEs, or summary files unless asked, but fix any doc
   your change makes wrong. Keep handoffs and commit messages brief.
6. **I make every commit.** Never commit, push, or sync. Leave your changes uncommitted
   and hand off: what changed, the checks you ran, anything out of scope, and the
   commits you suggest.

## Safety Rules

A change that breaks one of these isn't done:

- **Unknown is never empty.** A source that is stale or has never loaded, or a query
  outside the data's coverage, gets an error, never an answer as if no airspace were there.
- **A vertical value carries its unit and reference,** and only the named conversion
  that owns it converts it.
- **Input is validated before it reaches the domain,** geometry, bounding boxes and
  times included, and the GeoJSON we write follows RFC 7946.
- **The service sets the fields it owns:** IDs, versions, timestamps and provenance. A
  request never does.

## Standards

`docs/standards/` holds the detail behind these rules. Read what applies before you start:

| Read | Before |
|---|---|
| `docs/standards/testing.md` | Writing tests |
| `docs/standards/clean-code.md` | Writing or reviewing code |
| `docs/standards/airspace-data.md` | Touching geometry, vertical limits, time, a source, or anything that reads or writes GeoJSON |
| `docs/standards/security.md` | Touching a handler, input, a source, or what reaches a response or a log |
| `docs/standards/performance.md` | Adding a request, a query, an index, a cache, or a source fetch or load |
| `docs/GLOSSARY.md` | Naming anything |
| `docs/standards/documentation.md` | Writing a doc, a comment, or a commit message |

## Commands

Each check prints little unless something fails, so go by the exit code.

```bash
go test -race ./<pkg> -run 'TestName'                           # while red and green
golangci-lint fmt && golangci-lint run && go test -race ./...   # after every change
make check                                                      # before handoff
```

When a standard or skill calls for them:

```bash
make mutate                                               # mutation testing
go test ./<pkg> -run '^$' -fuzz FuzzName -fuzztime 30s    # fuzz one target
```

Run `go mod tidy` after changing dependencies. Learn an API with
`go doc ./<pkg> [Symbol]` and a package's imports with `go list -deps ./<pkg>` before
opening files.

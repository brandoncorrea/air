# Clean Code — Go

## Go First

- **Write for the latest Go,** including idioms newer than you may know, like
  `errors.AsType` and iterators.
- **`golangci-lint fmt` decides layout.** Never hand-format around it.

## Naming

- **Initialisms keep one case:** `airspaceID`, `sourceURL`, `floorMSL`, `decodeGeoJSON`.
- **Don't stutter.** The package name is part of every exported name: `http.Client`,
  not `http.HTTPClient`.
- **Name what a thing is or does, as briefly as its context allows:** `i` for a loop
  index, `remainingPositions` across forty lines. A generic name like `data` or `result`
  is fine when the context already says what it holds. Go's short names (`ctx`, `err`,
  `ok`, `w`, `r`) are idiom; invented abbreviations (`alt`, `elev`, `mgr`) aren't.
- **Put a unit in the name when the type doesn't carry it:** `radiusNauticalMiles`,
  `maxDeviationMeters`. A vertical value carries its unit and reference in its type instead.
- **A boolean reads as a question** (`isClosed`), and a getter is `Ceiling()`, not
  `GetCeiling()`; `Get` is for operations that fetch.
- **Use the glossary's words in its sense only.** `docs/GLOSSARY.md` decides what
  *airspace*, *feature*, *altitude* and *boundary* mean here.
- **Unexported by default.** Export what another package, or a black-box test, needs.

## Functions

- **Keep them short:** about 20 lines, not counting `if err != nil` guards. Past 40, a
  function does more than one thing.
- **Use whitespace to separate ideas,** as a typographer would, so a reader can scan
  the code before reading it.
- **Take at most three parameters,** not counting `ctx`; past that, take one struct. For
  a constructor, that's a `Config` whose optional settings and test seams are fields,
  with the zero value meaning the default, and the constructor returns an error when a
  required field is missing. Don't write functional options (`WithX`).
- **Drop a parameter every caller sets the same way.**
- **Name a compound condition** for what it means, not how it's computed.
- **Put a side effect in the name,** or in a function of its own. An encoder that also
  converts a floor to another reference is two functions.

## Errors

- **Wrap with context:** `fmt.Errorf("load %s: %w", sourceName, err)`.
- **Never match an error by its text.**
- **Handle an error once:** log it or return it, not both.
- **Panic only on a broken invariant.** `Must*` functions run at startup and in tests,
  never on a request or a source load.
- **Ignore an error only when nothing can act on it,** like a deferred `Close` of
  something you only read, or a failed write to a response. Anywhere else, handle it or
  return it, and never discard one with `_ =`.
- **Report "not found" with `(T, bool)` or a sentinel error,** not a nil pointer.
- **Keep error mapping apart.** A function that turns errors into responses does little else.

## One Way to Do It

- **Logs** put the error under `"error"`.
- **Enum values** come from their typed constants, never string literals: GeoJSON's
  `"Polygon"`, a reference's `"MSL"`. Name any other unexplained number or string as a
  constant: `metersPerFoot`, not `0.3048`.
- **Acceptance scenarios** run through `behave`, and Python appears nowhere else.
- **The database's schema changes** only through a migration in
  `internal/postgis/migrations`, which `postgis.Migrate` runs with goose. Go reaches the
  database with pgx.
- **A source is fetched** with `fetch.Client`, one per source, never an `http.Client` of
  your own.
- **The first time something can be done two ways,** like a retry or a response
  writer, choose one and add it here.

## Interfaces

- **Define an interface where it's used,** with only the methods its user calls.
- **Add an interface only for a second implementation;** an in-memory one counts.
- **Honor the whole contract.** An implementation that can't fail where the real one
  can lies to every test that uses it.

## Packages and Files

- **Name a package for what it does in the domain,** never for a layer (`services`,
  `models`) or a grab bag (`utils`, `common`, `helpers`). The tree should say "airspace
  service", not "web service".
- **Keep the domain free of transport.** The airspace model knows nothing about HTTP or
  GeoJSON; handlers and encoders depend on it, never the reverse, and `cmd/` only wires
  packages together.
- **A group of handlers gets its own package,** named for what it serves and exporting
  one function that registers its routes. One place wires every package in.
- **Domain-free helpers** that only trim standard-library ceremony go in an extension
  package named for what they extend, plus an `x` (`slicesx` would extend `slices`). A
  helper that knows the domain sits next to its caller.
- **Order a file like a newspaper:** types, constructors, exported functions, then the
  helpers they call, each near its caller.
- **Keep files under about 200 lines and lines under about 100.** Past 400 lines, a
  file holds more than one subject, and `gofmt` never wraps a long line for you.
- **Delete dead code,** and the tests that only covered it. The compiler catches unused
  imports and locals; unused functions, types and exports are on you.

## Traceable Code

Write the obvious version; agents and people misread clever code. Name each step of a
geometry algorithm, and cite a reference for any formula you didn't derive. Avoid what
`gopls` can't trace: behavior driven by `reflect`, string keys standing in for calls,
and `any` or `map[string]any` where a type would do. A feature's properties are a struct.

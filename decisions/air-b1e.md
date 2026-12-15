# air-b1e — Decide whether ui/ gets mutation testing

## D1. Orchestrator ruling O1: Stryker for ui/src, in its own package

Ruled by the orchestrator, not the owner (mailbox, `O1`):

- StrykerJS mutates `ui/src`'s TypeScript, from its own package `ui/mutation/`, with exact
  pins and a lockfile. `make -C ui mutate` installs it with `npm ci`; it stays out of
  `make -C ui check`, `ui/package.json` and the image.
- R5 binds: `make -C ui mutate` covers the lines the branch changes against `master`, and
  `make -C ui mutate-all` all of `src`, for checkpoints.
- `inPlace: true`, guarded: refuse to start with uncommitted changes in `ui/src`, and fail
  if `ui/src` differs from `HEAD` afterwards.
- `check.yml` runs `make -C ui mutate` with `make -C ui check`, and `mutate-all` on a
  checkpoint. A `// Stryker disable` is never allowed in code that decides what the map
  tells about airspace, like `airspaceAnswer.ts`.
- `ui/mutation` audits with `npm audit --audit-level=high`; the three moderates left are D3.

## D2. Calls inside the ruling

- **`inPlace` is needed:** Stryker 10's sandbox calls `ts.parseConfigFileTextToJson`, which
  TypeScript 7 lacks, so it crashes without it. Its temp dir is `node_modules/.stryker-tmp`,
  as vitest would run the backup's copy of the tests anywhere else in `ui/`.
- **Changed lines** come from `git diff -U0 --relative --merge-base <base> HEAD`, so they
  are committed lines; the guard keeps the working tree equal to them. A changed test has
  the whole of its source file mutated, since a weakened test changes no source line.
- **Timeouts:** Stryker counts a timed-out mutant as detected, where Go's run fails on one
  (`docs/standards/testing.md`). Left as it is: a timeout here would be a mutant that makes
  code loop, which the tests would also have to miss. Revisit if one shows in a log.
- **Survivors outside `airspaceAnswer.ts`** (133 in the components, `mapStyle.ts`,
  `initialView.ts`, `ApiStatus.tsx`, `main.tsx`; most are covered today only by `ui/e2e`)
  are too many for this bead: filed as air-wdt, which must land before the next
  checkpoint's full run.
- **`airspaceAnswer.ts` has none left.** Four were equivalent (`?.` after a length check,
  `ring[index ± 1]` over the same adjacent pairs, an emptied `default`), so the code was
  rewritten to have none (`isClosed`, `ring.slice(1)`, an `if` before the final `return`).

## D3. The three moderate advisories in `ui/mutation`

`npm audit` there reports three moderates, in `minimatch` (GHSA-g3hv-75wg-m249,
GHSA-c859-jr93-m5j4) and the two Stryker packages that depend on it, `@stryker-mutator/core`
and `@stryker-mutator/vitest-runner`. No fix exists. Each is a denial of service through
crafted input to a glob function. Stryker runs on our own code on a developer's Mac or in
CI, never in the image or on a request path, and feeds `minimatch` only its own
configuration and our file names. `--audit-level=high` fails any high or critical advisory,
and `ui/package.json`'s `npm audit` is unchanged and clean. (`npm audit fix` cleared the `qs`
and `typed-rest-client` advisories the first version of this record also listed.)

## D4. Orchestrator ruling O2: what round 1 settled

Ruled by the orchestrator, not the owner (mailbox, `O2`):

1. A changed, deleted or moved test mutates all of `ui/src`, as Go's run mutates a test's
   whole package.
2. A mutant with no verdict (a timeout, a runtime error or a compile error) fails the run,
   as in Go. A timeout that is a real hang means the test must fail fast; never raise the
   limit.
3. `make -C ui check` fails when anything in `ui/` outside `ui/mutation/` holds Stryker's
   instrumentation or its `// @ts-nocheck` header.
4. `docs/standards/testing.md` states that Stryker keeps only mutants whose whole node lies
   in a changed range.

## D5. Calls in answering round 1

- **Stryker's type-check disabling is off** (`disableTypeChecks: false`): vitest doesn't
  type-check, so it changes nothing about the verdicts, and an interrupted run no longer
  edits files outside `src`.
- **`ui/mutation/.npmrc` sets `omit=peer`**, so `npm ci` installs no second vitest or vite
  for the runner: it finds `ui/node_modules`'s, so the mutants run on what `make -C ui check`
  runs on. It also drops `fsevents`, whose install script nothing approved.
- **`mutate.ts` and the tools are tested in `ui/mutation/*.test.ts`** with a stand-in for
  Stryker in a scratch repository. Stryker can't mutate `mutate.ts` (its tests run it in a
  child process, outside the coverage Stryker sees), so each of its lines was swept by hand
  (47 mutants; log in the mailbox's `files/`); three survive as equivalent: `encoding:
  'ascii'`, `--short` for `--porcelain`, and `trimEnd` for `trim`, none of which changes
  whether the tree is clean. `targets.ts` and `leftovers.ts` score 100% under Stryker.
- **Two `// Stryker disable next-line StringLiteral` in `targets.ts`**: the initial values of
  `before` and `after`, which a file's header always sets before a hunk reads them.
